package main

import (
	"bytes"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

var cityID = regexp.MustCompile(`^[A-Za-z0-9]{20}(?:@[0-3])?$`)

type cityCredentials struct {
	Email    string `json:"email"`
	Password string `json:"password"`
	Version  string `json:"version"`
}

type citySession struct {
	CredentialID string `json:"credential_id"`
	Device       string `json:"device_id"`
	SID          string `json:"sid"`
	UID          int64  `json:"uid"`
}

type cityClient struct {
	http *http.Client
	base string
}

var errCityRejected = errors.New("Riichi City rejected the request")

func (c cityClient) request(route, version string, session citySession, body any, target any) error {
	cookies := map[string]any{"channel": "default", "deviceid": session.Device, "lang": "en", "version": version, "platform": "pc"}
	if session.SID != "" {
		cookies["sid"] = session.SID
	}
	if session.UID != 0 {
		cookies["uid"], cookies["region"] = session.UID, "cn"
	}
	header, _ := json.Marshal(cookies)
	payload, err := json.Marshal(body)
	if err != nil {
		return err
	}
	if body == nil {
		payload = nil
	}
	req, err := http.NewRequest(http.MethodPost, c.base+route, bytes.NewReader(payload))
	if err != nil {
		return fail(5, "Could not construct the Riichi City request.")
	}
	req.Header.Set("Cookies", string(header))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "UnityPlayer/2020.3.42f1c1 (UnityWebRequest/1.0, libcurl/7.52.0-DEV)")
	req.Header.Set("X-Unity-Version", "2020.3.42f1c1")
	res, err := c.http.Do(req)
	if err != nil {
		if os.IsTimeout(err) {
			return fail(6, "Riichi City request timed out.")
		}
		return fail(5, "Riichi City HTTPS request failed.")
	}
	defer res.Body.Close()
	if res.StatusCode == http.StatusUnauthorized || res.StatusCode == http.StatusForbidden {
		return errCityRejected
	}
	if res.StatusCode != http.StatusOK {
		return fail(5, "Riichi City returned HTTP %d.", res.StatusCode)
	}
	const limit = 16 << 20
	raw, err := io.ReadAll(io.LimitReader(res.Body, limit+1))
	if err != nil {
		if os.IsTimeout(err) {
			return fail(6, "Riichi City response timed out.")
		}
		return fail(5, "Could not read the Riichi City response.")
	}
	var envelope struct {
		Code *int            `json:"code"`
		Data json.RawMessage `json:"data"`
	}
	if len(raw) > limit || json.Unmarshal(raw, &envelope) != nil || envelope.Code == nil {
		return fail(8, "Invalid Riichi City response.")
	}
	if *envelope.Code != 0 {
		return errCityRejected
	}
	if len(envelope.Data) == 0 || json.Unmarshal(envelope.Data, target) != nil {
		return fail(8, "Invalid Riichi City response data.")
	}
	return nil
}

func (c cityClient) login(creds cityCredentials, identity string) (citySession, error) {
	var device [20]byte
	rand.Read(device[:])
	session := citySession{CredentialID: identity, Device: fmt.Sprintf("%x", device)}
	if err := c.request("/users/initSession", creds.Version, session, nil, &session.SID); err != nil {
		if errors.Is(err, errCityRejected) {
			err = fail(3, "Riichi City session initialization was rejected. Check version.")
		}
		return session, err
	}
	if session.SID == "" {
		return session, fail(8, "Riichi City returned an empty session.")
	}
	var account struct {
		User struct {
			ID int64 `json:"id"`
		} `json:"user"`
	}
	err := c.request("/users/emailLogin", creds.Version, session, map[string]string{"email": creds.Email, "passwd": creds.Password}, &account)
	if errors.Is(err, errCityRejected) {
		err = fail(3, "Riichi City login was rejected. Check the credential file.")
	}
	if err != nil {
		return session, err
	}
	session.UID = account.User.ID
	if session.UID == 0 {
		return session, fail(8, "Riichi City returned no user ID.")
	}
	return session, nil
}

func runCity(command string, args []string, config string, timeout time.Duration) error {
	if command == "convert" {
		if len(args) != 0 {
			return fail(2, "Usage: paifu --site riichi-city convert < raw.json")
		}
		const limit = 16 << 20
		raw, err := io.ReadAll(io.LimitReader(os.Stdin, limit+1))
		if err != nil || len(raw) > limit {
			return fail(8, "Could not read Riichi City JSON (limit 16 MiB).")
		}
		data, err := cityMJAI(raw)
		if err != nil {
			return err
		}
		_, err = os.Stdout.Write(data)
		return err
	}
	var id, output string
	switch command {
	case "auth":
		if len(args) != 0 && (len(args) != 1 || args[0] != "check") {
			return fail(2, "Use auth or auth check with the Riichi City config file.")
		}
	case "fetch":
		input, dir, err := fetchArgs(args)
		if err != nil {
			return err
		}
		if !cityID.MatchString(input) {
			return fail(2, "Expected a Riichi City record ID, optionally followed by @0 through @3.")
		}
		id, _, _ = strings.Cut(input, "@")
		output = dir
	default:
		return fail(2, "Expected init, auth, fetch, or convert for Riichi City.")
	}
	storage, err := storageForSite(config, "riichi-city")
	if err != nil {
		return err
	}
	var creds cityCredentials
	unified, err := readSite(storage.config, "riichi-city", &creds)
	if !unified && storage.legacyCity != "" && creds.Email == "" && creds.Password == "" && (err == nil || errors.Is(err, os.ErrNotExist)) {
		err = readPrivateJSON(storage.legacyCity, &creds)
	}
	if err != nil || strings.TrimSpace(creds.Email) == "" || creds.Password == "" || strings.TrimSpace(creds.Version) == "" {
		return fail(3, "Set email, password and version in the private Riichi City config at %s.", storage.config)
	}
	creds.Email = strings.TrimSpace(creds.Email)
	creds.Version = strings.TrimSpace(creds.Version)
	c := cityClient{http: &http.Client{Timeout: timeout, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}, base: "https://alicdn.mahjong-jp.net"}
	identity := credentialID(credentials{UID: strings.TrimSpace(creds.Email), Token: creds.Password + "\x00" + creds.Version})
	var session citySession
	validSession := func(path string) bool {
		return readPrivateJSON(path, &session) == nil && session.CredentialID == identity &&
			session.SID != "" && session.Device != "" && session.UID != 0
	}
	cached := validSession(storage.state)
	if !cached && storage.legacyCityState != "" && validSession(storage.legacyCityState) {
		if err := savePrivateJSON(storage.state, session); err != nil {
			return err
		}
		cached = true
	}
	login := func() error {
		var err error
		session, err = c.login(creds, identity)
		if err != nil {
			return err
		}
		return savePrivateJSON(storage.state, session)
	}
	if command == "auth" || !cached {
		if err := login(); err != nil {
			return err
		}
	}
	if command == "auth" {
		fmt.Fprintln(os.Stderr, "Riichi City authentication succeeded.")
		return nil
	}
	var raw json.RawMessage
	fetch := func() error {
		return c.request("/record/getRoomData", creds.Version, session, map[string]any{"isObserve": false, "keyValue": id}, &raw)
	}
	err = fetch()
	if cached && errors.Is(err, errCityRejected) {
		if err = login(); err == nil {
			err = fetch()
		}
	}
	if errors.Is(err, errCityRejected) {
		return fail(7, "Riichi City refused access to that record ID.")
	}
	if err != nil {
		return err
	}
	data, err := cityMJAI(raw)
	if err != nil {
		return err
	}
	if output == "-" {
		_, err = os.Stdout.Write(data)
		return err
	}
	if err := os.MkdirAll(output, 0700); err != nil {
		return fail(9, "Could not create the output directory.")
	}
	root, err := os.OpenRoot(output)
	if err != nil {
		return fail(9, "Could not open the output directory.")
	}
	defer root.Close()
	name := "riichi_city_" + id + ".mjai"
	if err := saveOutput(root, name, func(out io.Writer) error {
		_, err := out.Write(data)
		return err
	}); err != nil {
		return err
	}
	fmt.Fprintln(os.Stderr, filepath.Join(output, name))
	return nil
}
