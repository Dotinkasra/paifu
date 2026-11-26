package main

import (
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"

	"github.com/gorilla/websocket"
	"google.golang.org/protobuf/reflect/protoreflect"
)

const (
	jpOrigin        = "https://game.mahjongsoul.com"
	jpHost          = "jpgs.mahjongsoul.com"
	jpSettings      = "https://appstatic.mahjongsoul.com/v4/jp/clientbundlesettings/jp-release.json"
	versionMetadata = "https://git.honk.li/czen/mjs_src/raw/branch/master/meta.json"
	maxBytes        = 16 << 20
	jpOAuth         = 21
)

type failure struct {
	code    int
	message string
}

func (e *failure) Error() string { return e.message }
func fail(code int, format string, values ...any) error {
	return &failure{code, fmt.Sprintf(format, values...)}
}
func status(err error) int {
	var e *failure
	if errors.As(err, &e) {
		return e.code
	}
	return 1
}

type credentials struct {
	UID    string `json:"uid"`
	Token  string `json:"token"`
	Access string `json:"access_token,omitempty"`
}

type client struct {
	http    *http.Client
	timeout time.Duration
}

func newClient(timeout time.Duration) client {
	return client{&http.Client{Timeout: timeout, CheckRedirect: func(*http.Request, []*http.Request) error {
		return http.ErrUseLastResponse
	}}, timeout}
}

func (c client) download(raw, label string, limit int) ([]byte, error) {
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "https" || u.User != nil {
		return nil, fail(5, "%s: invalid HTTPS destination.", label)
	}
	host := u.Hostname()
	if raw != versionMetadata && !strings.HasSuffix(host, ".mahjongsoul.com") && !strings.HasSuffix(host, ".maj-soul.com") {
		return nil, fail(5, "%s: unexpected HTTPS destination.", label)
	}
	if port := u.Port(); port != "" && port != "443" && port != "5333" {
		return nil, fail(5, "%s: unexpected HTTPS port.", label)
	}
	resp, err := c.http.Get(raw)
	if err != nil {
		return nil, networkError(label, err, 5)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		if label == "Replay data" && (resp.StatusCode == 403 || resp.StatusCode == 404) {
			return nil, fail(7, "%s: HTTP %d.", label, resp.StatusCode)
		}
		return nil, fail(5, "%s: HTTP %d.", label, resp.StatusCode)
	}
	bytes, err := io.ReadAll(io.LimitReader(resp.Body, int64(limit)+1))
	if err != nil {
		return nil, networkError(label, err, 5)
	}
	if len(bytes) > limit {
		return nil, fail(8, "%s: response exceeds the size limit.", label)
	}
	return bytes, nil
}

func networkError(operation string, err error, code int) error {
	var dns *net.DNSError
	var network net.Error
	switch {
	case errors.As(err, &dns):
		return fail(code, "%s: DNS lookup failed.", operation)
	case errors.As(err, &network) && network.Timeout():
		if code == 6 {
			return fail(6, "%s: RPC timed out.", operation)
		}
		return fail(code, "%s: connection timed out.", operation)
	default:
		if code == 6 {
			code = 5
		}
		return fail(code, "%s: connection failed.", operation)
	}
}

var versionPattern = regexp.MustCompile(`^[0-9]+\.[0-9]+\.[0-9]+$`)
var htmlVersions = regexp.MustCompile(`["']?(productVersion|resourceVersion)["']?\s*[:=]\s*["']([0-9.]+)["']`)

type versions struct{ product, resource, route string }

func (v versions) clientVersion() string { return "WebGL_2022-" + v.resource }

func (c client) discover(product, resource string) (versions, error) {
	if product == "" || resource == "" {
		html, err := c.download(jpOrigin+"/", "JP client page", 1<<20)
		if err != nil {
			return versions{}, err
		}
		for _, m := range htmlVersions.FindAllStringSubmatch(string(html), -1) {
			if product == "" && m[1] == "productVersion" {
				product = m[2]
			}
			if resource == "" && m[1] == "resourceVersion" {
				resource = m[2]
			}
		}
	}
	if product == "" {
		body, err := c.download(jpSettings, "JP client settings", 1<<20)
		if err != nil {
			return versions{}, err
		}
		var settings struct {
			Product string `json:"productVersion"`
		}
		if json.Unmarshal(body, &settings) == nil {
			product = settings.Product
		}
	}
	if !versionPattern.MatchString(product) {
		return versions{}, fail(4, "JP product version unavailable. Set PAIFU_PRODUCT_VERSION.")
	}
	if resource == "" {
		body, err := c.download(versionMetadata, "JP version metadata", 1<<20)
		if err != nil {
			return versions{}, fail(4, "%s Set PAIFU_RESOURCE_VERSION.", err)
		}
		var metadata struct {
			JP struct {
				Product  string `json:"product_version"`
				Resource string `json:"resource_version"`
			} `json:"jp"`
		}
		if json.Unmarshal(body, &metadata) == nil && metadata.JP.Product == product {
			resource = metadata.JP.Resource
		}
	}
	if !versionPattern.MatchString(resource) {
		return versions{}, fail(4, "JP resource version unavailable for product %s. Set PAIFU_RESOURCE_VERSION.", product)
	}
	query := url.Values{"platform": {"Web"}, "version": {product}, "lang": {"jp"}}
	body, err := c.download("https://"+jpHost+"/api/clientgate/routes?"+query.Encode(), "JP route discovery", 1<<20)
	if err != nil {
		return versions{}, err
	}
	var response struct {
		Data struct{ Routes []struct{ ID, Domain string } }
	}
	if json.Unmarshal(body, &response) == nil {
		for _, route := range response.Data.Routes {
			host, _, _ := strings.Cut(route.Domain, ":")
			if host == jpHost && route.ID != "" {
				return versions{product, resource, route.ID}, nil
			}
		}
	}
	return versions{}, fail(4, "JP gateway routes have an unexpected format.")
}

type lobby struct {
	conn    *websocket.Conn
	schema  protoreflect.FileDescriptor
	timeout time.Duration
	id      uint16
}

func (l *lobby) call(service, method string, values map[string]any) (message, error) {
	rpc := l.schema.Services().ByName(protoreflect.Name(service)).Methods().ByName(protoreflect.Name(method))
	payload, err := encode(rpc.Input(), values)
	if err != nil {
		return nil, fail(8, "Protobuf schema is incompatible with %s.", method)
	}
	wrapper := l.schema.Messages().ByName("Wrapper")
	data, err := encode(wrapper, map[string]any{"name": ".lq." + service + "." + method, "data": payload})
	if err != nil {
		return nil, fail(8, "Could not encode an RPC envelope.")
	}
	head := []byte{2, 0, 0}
	binary.LittleEndian.PutUint16(head[1:], l.id)
	l.id++
	deadline := time.Now().Add(l.timeout)
	if err := l.conn.SetWriteDeadline(deadline); err != nil {
		return nil, networkError(method, err, 6)
	}
	if err := l.conn.WriteMessage(websocket.BinaryMessage, append(head, data...)); err != nil {
		return nil, networkError(method, err, 6)
	}
	if err := l.conn.SetReadDeadline(deadline); err != nil {
		return nil, networkError(method, err, 6)
	}
	for {
		kind, frame, err := l.conn.ReadMessage()
		if err != nil {
			return nil, networkError(method, err, 6)
		}
		if kind == websocket.BinaryMessage && len(frame) != 0 && frame[0] == 1 {
			continue
		}
		if kind != websocket.BinaryMessage || len(frame) < 3 || frame[0] != 3 || frame[1] != head[1] || frame[2] != head[2] {
			return nil, fail(8, "Unexpected response frame for %s.", method)
		}
		envelope, err := decode(wrapper, frame[3:])
		if err != nil {
			return nil, fail(8, "Invalid protobuf envelope for %s.", method)
		}
		reply, err := decode(rpc.Output(), field(envelope, "data").Bytes())
		if err != nil {
			return nil, fail(8, "Invalid protobuf response for %s.", method)
		}
		errorField := reply.Descriptor().Fields().ByName("error")
		if errorField != nil && reply.Has(errorField) {
			code := field(reply.Get(errorField).Message(), "code").Uint()
			if code != 0 {
				return nil, rpcFailure(method, code)
			}
		}
		return reply, nil
	}
}

func rpcFailure(method string, code uint64) error {
	switch {
	case code == 6 || code == 151:
		return fail(4, "%s: JP gateway rejected the RPC or client version (%d).", method, code)
	case method == "fetchGameRecord":
		return fail(7, "%s: server rejected the replay request (%d).", method, code)
	case strings.HasPrefix(method, "oauth2"):
		return fail(3, "%s: server rejected authentication (%d).", method, code)
	default:
		return fail(5, "%s: server rejected the request (%d).", method, code)
	}
}

func (c client) connect(v versions, schema protoreflect.FileDescriptor) (*lobby, error) {
	dialer := websocket.Dialer{HandshakeTimeout: c.timeout}
	conn, response, err := dialer.Dial("wss://"+jpHost+"/gateway", http.Header{"Origin": {jpOrigin}})
	if err != nil {
		if response != nil {
			response.Body.Close()
		}
		return nil, networkError("JP lobby WebSocket", err, 5)
	}
	conn.SetReadLimit(maxBytes)
	l := &lobby{conn: conn, schema: schema, timeout: c.timeout}
	reply, err := l.call("Route", "requestConnection", map[string]any{
		"type": 1, "route_id": v.route, "timestamp": time.Now().UnixMilli(), "platform": "Web",
	})
	if err == nil && field(reply, "result").Uint() != 1 {
		err = fail(4, "JP gateway rejected route negotiation.")
	}
	if err == nil {
		_, err = l.call("Route", "heartbeat", map[string]any{"platform": 11})
	}
	if err != nil {
		conn.Close()
		return nil, err
	}
	return l, nil
}

func (l *lobby) authenticate(v versions, creds *credentials) (bool, error) {
	if creds.Access != "" {
		err := l.login(v, creds.Access)
		if err == nil || status(err) != 3 {
			return false, err
		}
	}
	reply, err := l.call("Lobby", "oauth2Auth", map[string]any{
		"type": jpOAuth, "code": creds.Token, "uid": creds.UID, "client_version_string": v.clientVersion(),
	})
	if err != nil {
		return false, err
	}
	access := field(reply, "access_token").String()
	if access == "" {
		return false, fail(3, "OAuth returned no access token. Run auth again.")
	}
	if err := l.login(v, access); err != nil {
		return false, err
	}
	creds.Access = access
	return true, nil
}

func (l *lobby) login(v versions, access string) error {
	reply, err := l.call("Lobby", "oauth2Check", map[string]any{"type": jpOAuth, "access_token": access})
	if err != nil {
		return err
	}
	if !field(reply, "has_account").Bool() {
		return fail(3, "OAuth credentials are not linked to a JP account.")
	}
	_, err = l.call("Lobby", "oauth2Login", map[string]any{
		"type": jpOAuth, "access_token": access, "tag": "jp", "random_key": randomUUID(),
		"client_version_string": v.clientVersion(),
		"client_version":        map[string]string{"package": v.product, "resource": v.resource},
		"device":                map[string]any{"platform": "pc", "hardware": "pc", "is_browser": true, "os": "mac", "sale_platform": "web"},
		"currency_platforms":    []int{1, 3, 5, 9, 12},
	})
	return err
}

func (c client) fetch(l *lobby, v versions, uuid string) (replay, error) {
	reply, err := l.call("Lobby", "fetchGameRecord", map[string]any{"game_uuid": uuid, "client_version_string": v.clientVersion()})
	if err != nil {
		return replay{}, err
	}
	data := field(reply, "data").Bytes()
	if len(data) == 0 {
		dataURL := field(reply, "data_url").String()
		if dataURL == "" {
			return replay{}, fail(7, "Replay is unavailable or the account has no access.")
		}
		data, err = c.download(dataURL, "Replay data", maxBytes)
		if err != nil {
			return replay{}, err
		}
	}
	result, err := decodeReplay(l.schema, reply, data)
	if err != nil {
		return replay{}, fail(8, "Could not decode replay: %s.", err)
	}
	return result, nil
}
