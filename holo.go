package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
)

const holoHost = "jp-prd-replay.holo-jong.com"

var holoID = regexp.MustCompile(`(?i)^([0-9a-f]{8}(?:-[0-9a-f]{4}){3}-[0-9a-f]{12})(@[0-3])?$`)

func holoReplayID(input string) (string, bool, error) {
	if u, err := url.Parse(input); err == nil && strings.EqualFold(u.Hostname(), holoHost) {
		if u.Scheme != "https" || u.User != nil || (u.Port() != "" && u.Port() != "443") {
			return "", true, fail(2, "Expected an HTTPS Holojong replay URL.")
		}
		path, ok := strings.CutPrefix(u.Path, "/replay/")
		if !ok || !strings.HasSuffix(path, ".rec") {
			return "", true, fail(2, "Invalid Holojong replay URL.")
		}
		input = strings.TrimSuffix(path, ".rec")
		match := holoID.FindStringSubmatch(input)
		if match != nil {
			return strings.ToLower(match[1]), true, nil
		}
		return "", true, fail(2, "Invalid Holojong replay UUID.")
	}
	if m := holoID.FindStringSubmatch(input); m != nil {
		return strings.ToLower(m[1]), m[2] != "", nil
	}
	return "", false, fail(2, "Expected a Holojong replay URL or UUID, optionally followed by @0 through @3.")
}

func fetchHolo(client *http.Client, base, id string) ([]byte, error) {
	res, err := client.Get(base + "/replay/" + id + ".rec")
	if err != nil {
		if e, ok := err.(interface{ Timeout() bool }); ok && e.Timeout() {
			return nil, fail(6, "Holojong download timed out.")
		}
		return nil, fail(5, "Could not connect to the Holojong replay CDN.")
	}
	defer res.Body.Close()
	switch res.StatusCode {
	case http.StatusOK:
	case http.StatusNotFound, http.StatusGone, http.StatusForbidden:
		return nil, fail(7, "Holojong replay unavailable or expired.")
	default:
		return nil, fail(5, "Holojong replay CDN returned HTTP %d.", res.StatusCode)
	}
	raw, err := io.ReadAll(io.LimitReader(res.Body, maxBytes+1))
	if err != nil {
		return nil, fail(5, "Could not read the Holojong replay.")
	}
	if len(raw) > maxBytes {
		return nil, fail(8, "Holojong replay exceeds 16 MiB.")
	}
	return raw, nil
}

func runHolo(id string, output outputOptions, timeout time.Duration) error {
	client := &http.Client{Timeout: timeout, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	raw, err := fetchHolo(client, "https://"+holoHost, id)
	if err != nil {
		return err
	}
	mjai, err := holoMJAI(raw)
	if err != nil {
		return fail(8, "Holojong replay conversion failed: %v", err)
	}
	return emitRecords(output, "holojong_paifu_"+id, mjai)
}

type holoMap map[string]any

func holoArray(v any) []any    { a, _ := v.([]any); return a }
func holoObject(v any) holoMap { a, _ := v.(map[string]any); return a }
func holoAt(a []any, i int) any {
	if i < 0 || i >= len(a) {
		return nil
	}
	return a[i]
}
func holoInteger(v any) (int, bool) {
	switch value := v.(type) {
	case int:
		return value, true
	case string:
		i, err := strconv.Atoi(value)
		return i, err == nil
	case float64:
		// A whole-valued MessagePack float is also a valid score or index.
		limit := math.Ldexp(1, strconv.IntSize-1)
		if value >= -limit && value < limit && value == math.Trunc(value) {
			return int(value), true
		}
	}
	return 0, false
}

func holoInt(v any, fallback int) int {
	if i, ok := holoInteger(v); ok {
		return i
	}
	return fallback
}
func holoText(v any) string { s, _ := v.(string); return s }

func holoTile(tile string) (string, error) {
	if len(tile) < 2 {
		return "", fmt.Errorf("invalid tile %q", tile)
	}
	t := soulTile(string([]byte{tile[1], tile[0]}))
	if _, err := tileNumber(t); err != nil {
		return "", err
	}
	return t, nil
}
func holoTiles(v any) ([]string, error) {
	a := holoArray(v)
	out := make([]string, len(a))
	for i, t := range a {
		var err error
		out[i], err = holoTile(holoText(t))
		if err != nil {
			return nil, err
		}
	}
	return out, nil
}
func holoHand(hand string) ([]string, error) {
	main, _, _ := strings.Cut(hand, ",")
	var suit byte
	var tiles []string
	for i := 0; i < len(main); i++ {
		b := main[i]
		if strings.ContainsRune("mpsz", rune(b)) {
			suit = b
			continue
		}
		tile, err := holoTile(string([]byte{suit, b}))
		if err != nil {
			return nil, err
		}
		tiles = append(tiles, tile)
	}
	return tiles, nil
}

type holoRound struct {
	out                           *json.Encoder
	n, wind, hand, honba, kyotaku int
	doraCount                     int
	lastSeat                      int
	lastTile                      string
	pending                       int
}

func (r *holoRound) seat(v any) int {
	s := holoInt(v, -1)
	if s < 0 || s >= r.n {
		return -1
	}
	return (s + r.hand) % r.n
}
func (r *holoRound) scores(v any) ([]int, error) {
	a := holoArray(v)
	if len(a) < r.n {
		return nil, fmt.Errorf("missing seat scores")
	}
	out := make([]int, r.n)
	for i := 0; i < r.n; i++ {
		score, ok := holoInteger(a[i])
		if !ok {
			return nil, fmt.Errorf("invalid score for round seat %d (%T)", i, a[i])
		}
		out[r.seat(i)] = score
	}
	return out, nil
}
func (r *holoRound) emit(e mjaiEvent) { r.out.Encode(e) }
func (r *holoRound) accept() {
	if r.pending >= 0 {
		r.emit(mjaiEvent{"type": "reach_accepted", "actor": r.pending})
		r.pending = -1
	}
}

func holoStart(out *json.Encoder, n int, m holoMap, total *int) (*holoRound, error) {
	r := &holoRound{out: out, n: n, wind: holoInt(m["zhuangfeng"], -1), hand: holoInt(m["jushu"], -1), honba: holoInt(m["changbang"], 0), lastSeat: -1, pending: -1, doraCount: 1}
	if r.wind < 0 || r.wind >= 4 || r.hand < 0 || r.hand >= n {
		return nil, fmt.Errorf("invalid round index")
	}
	carry := m["lizhibang"]
	if a := holoArray(carry); len(a) > 0 {
		carry = a[min(2, len(a)-1)]
	}
	r.kyotaku = holoInt(carry, 0)
	scores, err := r.scores(m["defen"])
	if err != nil {
		return nil, err
	}
	sum := 0
	for _, s := range scores {
		sum += s
	}
	if *total == 0 {
		*total = sum + r.kyotaku*1000
	}
	if rem := *total - sum; rem >= 0 && rem%1000 == 0 {
		r.kyotaku = rem / 1000
	}
	hands := make([][]string, n)
	start := holoArray(m["shoupai"])
	for i := 0; i < n; i++ {
		hand, err := holoHand(holoText(holoAt(start, i)))
		if err != nil {
			return nil, err
		}
		if len(hand) != 13 {
			return nil, fmt.Errorf("seat %d has %d starting tiles", i, len(hand))
		}
		hands[r.seat(i)] = hand
	}
	dora, err := holoTile(holoText(m["baopai"]))
	if err != nil {
		return nil, err
	}
	r.emit(mjaiEvent{"type": "start_kyoku", "bakaze": string(mahjongWinds[r.wind]), "kyoku": r.hand + 1, "honba": r.honba,
		"kyotaku": r.kyotaku, "oya": r.hand, "scores": scores, "dora_marker": dora, "tehais": hands})
	return r, nil
}

func holoMeld(text string) (tiles []string, called int, err error) {
	called = -1
	if len(text) < 2 {
		return nil, -1, fmt.Errorf("missing meld")
	}
	for i := 1; i < len(text); i++ {
		switch text[i] {
		case '+', '-', '=':
			if called >= 0 || len(tiles) == 0 {
				return nil, -1, fmt.Errorf("invalid meld direction")
			}
			called = len(tiles) - 1
		default:
			t, e := holoTile(string([]byte{text[0], text[i]}))
			if e != nil {
				return nil, -1, e
			}
			tiles = append(tiles, t)
		}
	}
	return tiles, called, nil
}

func (r *holoRound) action(tag int, body any) error {
	m := holoObject(body)
	if a := holoArray(body); tag == 8 && len(a) >= 4 {
		m = holoMap{"l": a[2], "m": a[3]}
	}
	seat := r.seat(m["l"])
	if seat < 0 && tag != 10 {
		return fmt.Errorf("invalid acting seat")
	}
	switch tag {
	case 3, 4, 5, 6:
		raw := holoText(m["p"])
		t, err := holoTile(raw)
		if err != nil {
			return err
		}
		if tag != 6 {
			r.accept()
			r.lastSeat, r.lastTile = seat, t
			r.emit(mjaiEvent{"type": "tsumo", "actor": seat, "pai": t})
			return nil
		}
		if strings.Contains(raw, "*") || holoInt(m["lizhiflag"], 0) > 0 {
			r.emit(mjaiEvent{"type": "reach", "actor": seat})
			r.pending = seat
		}
		r.emit(mjaiEvent{"type": "dahai", "actor": seat, "pai": t, "tsumogiri": strings.Contains(raw, "_")})
		r.lastSeat, r.lastTile = seat, t
	case 7, 8:
		tiles, called, err := holoMeld(holoText(m["m"]))
		if err != nil {
			return err
		}
		if tag == 7 {
			if called < 0 || (len(tiles) != 3 && len(tiles) != 4) || r.lastSeat < 0 || r.lastSeat == seat || r.lastTile != tiles[called] {
				return fmt.Errorf("call does not match discard")
			}
			r.accept()
			t := tiles[called]
			kind := "chi"
			if len(tiles) == 4 {
				kind = "daiminkan"
			} else if strings.TrimSuffix(tiles[0], "r") == strings.TrimSuffix(tiles[1], "r") {
				kind = "pon"
			}
			r.emit(mjaiEvent{"type": kind, "actor": seat, "target": r.lastSeat, "pai": t, "consumed": slices.Delete(tiles, called, called+1)})
		} else {
			if len(tiles) != 4 {
				return fmt.Errorf("invalid kan")
			}
			r.lastSeat, r.lastTile = seat, tiles[3]
			if called < 0 {
				r.emit(mjaiEvent{"type": "ankan", "actor": seat, "consumed": tiles})
			} else {
				r.emit(mjaiEvent{"type": "kakan", "actor": seat, "pai": tiles[3], "consumed": tiles[:3]})
			}
		}
	case 10:
		t, err := holoTile(holoText(m["baopai"]))
		if err != nil {
			return err
		}
		r.emit(mjaiEvent{"type": "dora", "dora_marker": t})
		r.doraCount++
	case 19:
		if r.n != 3 {
			return fmt.Errorf("north extraction in a four-player game")
		}
		r.lastSeat, r.lastTile = seat, "N"
		r.emit(mjaiEvent{"type": "kita", "actor": seat, "pai": "N"})
	case 20:
		if r.pending != seat {
			return fmt.Errorf("riichi confirmation without its declaration")
		}
		r.accept()
	}
	return nil
}

// Holojong may encode han counts as decimal strings. Some role names also
// represent both the prevailing and seat wind and need two editor entries.
func holoYaku(name string, han any, prevailing, seatWind string) []string {
	name = strings.TrimSpace(name)
	if name == "" {
		return nil
	}
	doubleWind := func(first, second string) []string {
		return []string{"場風 " + first + "(1飜)", "自風 " + second + "(1飜)"}
	}
	if name == "連風牌" {
		return doubleWind(prevailing, seatWind)
	}
	for _, prefix := range []string{"ダブル", "ダブ", "連風牌", "連風"} {
		if suffix, ok := strings.CutPrefix(name, prefix); ok {
			wind := strings.TrimSpace(suffix)
			if len([]rune(wind)) == 1 && strings.Contains("東南西北", wind) {
				return doubleWind(wind, wind)
			}
		}
	}
	switch name {
	case "場風牌", "役牌:場風牌":
		name = "場風 " + prevailing
	case "自風牌", "役牌:自風牌":
		name = "自風 " + seatWind
	case "ダブル立直":
		name = "両立直"
	default:
		for _, prefix := range []string{"三元牌 ", "翻牌 ", "役牌:", "役牌 "} {
			if dragon, ok := strings.CutPrefix(name, prefix); ok && (dragon == "白" || dragon == "發" || dragon == "発" || dragon == "中") {
				name = "役牌 " + strings.ReplaceAll(dragon, "発", "發")
				break
			}
		}
	}
	if value, ok := han.(string); ok {
		value = strings.TrimSpace(value)
		if strings.HasPrefix(value, "*") {
			return []string{name + "(役満)"}
		}
		han = value
	}
	if count, ok := holoInteger(han); ok && count >= 0 {
		return []string{fmt.Sprintf("%s(%d飜)", name, count)}
	}
	return []string{name}
}

func (r *holoRound) finish(tag int, body holoMap) error {
	if tag == 17 {
		kind := holoInt(body["pingjutype"], 1)
		reasons := []string{"", "exhaustive_draw", "sufonrenta", "kyushukyuhai", "suchareach", "sukaikan", "sanchaho"}
		if kind < 1 || kind >= len(reasons) {
			return fmt.Errorf("unknown draw type %d", kind)
		}
		if kind != 6 {
			r.accept()
		}
		delta := make([]int, r.n)
		if body["fenpei"] != nil {
			var err error
			delta, err = r.scores(body["fenpei"])
			if err != nil {
				return err
			}
		}
		tenpais := make([]bool, r.n)
		for i := 0; i < r.n; i++ {
			tenpais[r.seat(i)] = holoText(holoAt(holoArray(body["shoupai"]), i)) != ""
		}
		reason := reasons[kind]
		if kind == 1 && slices.ContainsFunc(delta, func(d int) bool { return d >= 4000 }) {
			reason = "nagashimangan"
		}
		r.emit(mjaiEvent{"type": "ryukyoku", "reason": reason, "deltas": delta, "tenpais": tenpais})
	} else {
		wins := holoArray(body["hules"])
		if len(wins) == 0 {
			return fmt.Errorf("missing winning hands")
		}
		for _, v := range wins {
			w := holoObject(v)
			winner := r.seat(w["l"])
			target := winner
			if w["fangzhongjia"] != nil {
				target = r.seat(w["fangzhongjia"])
			}
			if winner < 0 || target < 0 || target != r.lastSeat || r.lastTile == "" {
				return fmt.Errorf("win does not match the last action")
			}
			delta, err := r.scores(w["fenpei"])
			if err != nil {
				return err
			}
			ura, err := holoTiles(w["fubaopai"])
			if err != nil {
				return err
			}
			doras, err := holoTiles(w["baopai"])
			if err != nil {
				return err
			}
			for r.doraCount < len(doras) {
				r.emit(mjaiEvent{"type": "dora", "dora_marker": doras[r.doraCount]})
				r.doraCount++
			}
			pay := slices.Clone(delta)
			if winner == target {
				for i := range pay {
					if i != winner {
						pay[i] += r.honba * 100
					}
				}
			}
			fan, fu := holoInt(w["fanshu"], 0), holoInt(w["fu"], 0)
			desc := editorWinScore(mjaiLine{Actor: winner, Target: target, Fan: fan, Fu: fu, Points: holoInt(w["defen"], 0), Deltas: pay}, r.hand, r.n)
			liable := winner
			winds := []string{"東", "南", "西", "北"}
			detail := []any{winner, target, liable, desc}
			for _, y := range holoArray(w["hupai"]) {
				data := holoObject(y)
				if s := r.seat(data["baojia"]); s >= 0 {
					detail[2] = s
				}
				seatWind := winds[(winner-r.hand+r.n)%r.n]
				for _, label := range holoYaku(holoText(data["name"]), data["fanshu"], winds[r.wind], seatWind) {
					detail = append(detail, label)
				}
			}
			r.emit(mjaiEvent{"type": "hora", "actor": winner, "target": target, "pai": r.lastTile, "deltas": delta, "ura_markers": ura, "tenhou_detail": detail})
		}
	}
	r.emit(mjaiEvent{"type": "end_kyoku"})
	return nil
}

func holoMJAI(raw []byte) ([]byte, error) {
	value, err := holoUnpack(raw)
	if err != nil {
		return nil, err
	}
	root := holoArray(value)
	if len(root) < 6 {
		return nil, fmt.Errorf("invalid replay container")
	}
	players := holoArray(holoAt(holoArray(root[2]), 0))
	rules := holoArray(holoAt(holoArray(root[3]), 1))
	n := holoInt(holoAt(rules, 1), len(players))
	if n != 3 && n != 4 {
		return nil, fmt.Errorf("unsupported seat count %d", n)
	}
	logs := holoArray(holoObject(root[5])["messagelogs"])
	if len(logs) == 0 {
		logs = holoArray(holoAt(holoArray(root[5]), 1))
	}
	if len(logs) == 0 {
		return nil, fmt.Errorf("missing replay events")
	}
	qijia := 0
	for _, entry := range logs {
		row := holoArray(entry)
		if len(row) >= 2 && holoInt(row[0], -1) == 0 {
			qijia = holoInt(holoObject(row[1])["qijia"], 0)
			break
		}
	}
	if qijia < 0 || qijia >= n {
		return nil, fmt.Errorf("invalid initial dealer")
	}
	names := make([]string, n)
	for _, entry := range players {
		p := holoArray(holoAt(holoArray(entry), 1))
		i := holoInt(holoAt(p, 0), -1)
		if i >= 0 && i < n {
			names[(i-qijia+n)%n] = holoText(holoAt(holoArray(holoAt(p, 2)), 1))
		}
	}
	final := holoArray(holoAt(holoArray(root[4]), 0))
	if len(final) < n {
		return nil, fmt.Errorf("missing final scores")
	}
	scores := make([]int, n)
	for i := range scores {
		seat := (i + qijia) % n
		v, ok := holoInteger(final[seat])
		if !ok {
			return nil, fmt.Errorf("invalid final score for seat %d (%T)", seat, final[seat])
		}
		scores[i] = v
	}
	var output bytes.Buffer
	out := json.NewEncoder(&output)
	start := mjaiEvent{"type": "start_game", "names": names}
	if length := holoInt(holoAt(rules, 14), 0); length == 1 || length == 2 {
		start["game_length"] = length
	}
	out.Encode(start)
	var round *holoRound
	completed, total := 0, 0
	for i, entry := range logs {
		row := holoArray(entry)
		if len(row) < 2 {
			return nil, fmt.Errorf("invalid event %d", i+1)
		}
		tag := holoInt(row[0], -1)
		switch tag {
		case 2:
			if round != nil {
				return nil, fmt.Errorf("missing previous round result")
			}
			round, err = holoStart(out, n, holoObject(row[1]), &total)
		case 3, 4, 5, 6, 7, 8, 10, 19, 20:
			if round == nil {
				return nil, fmt.Errorf("action outside round")
			}
			err = round.action(tag, row[1])
		case 9, 17:
			if round == nil {
				return nil, fmt.Errorf("result outside round")
			}
			err = round.finish(tag, holoObject(row[1]))
			round = nil
			completed++
		}
		if err != nil {
			return nil, fmt.Errorf("event %d (tag %d): %w", i+1, tag, err)
		}
	}
	if round != nil || completed == 0 {
		return nil, fmt.Errorf("incomplete replay")
	}
	out.Encode(mjaiEvent{"type": "end_game", "scores": scores})
	return output.Bytes(), nil
}
