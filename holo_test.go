package main

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
	"slices"
	"testing"
)

func testPack(v any) []byte {
	switch v := v.(type) {
	case nil:
		return []byte{0xc0}
	case int:
		return []byte{0xd2, byte(v >> 24), byte(v >> 16), byte(v >> 8), byte(v)}
	case float64:
		return binary.BigEndian.AppendUint64([]byte{0xcb}, math.Float64bits(v))
	case float32:
		return binary.BigEndian.AppendUint32([]byte{0xca}, math.Float32bits(v))
	case string:
		return append([]byte{0xd9, byte(len(v))}, v...)
	case []any:
		b := []byte{0xdc, byte(len(v) >> 8), byte(len(v))}
		for _, item := range v {
			b = append(b, testPack(item)...)
		}
		return b
	case map[string]any:
		b := []byte{0xde, byte(len(v) >> 8), byte(len(v))}
		for key, item := range v {
			b = append(b, testPack(key)...)
			b = append(b, testPack(item)...)
		}
		return b
	default:
		panic("unsupported fixture value")
	}
}

func holoFixture() []byte {
	hand := "m123456789p12z12"
	players := []any{}
	for i, name := range []string{"South", "West", "North", "East"} {
		players = append(players, []any{nil, []any{i, nil, []any{nil, name}}})
	}
	rules := make([]any, 15)
	rules[1], rules[14] = 4, 2
	events := []any{
		[]any{0, map[string]any{"qijia": 3}},
		[]any{2, map[string]any{"zhuangfeng": 0, "jushu": 0, "defen": []any{25000, 25000, 25000, 25000}, "shoupai": []any{hand, hand, hand, hand}, "baopai": "z3"}},
		[]any{3, map[string]any{"l": 0, "p": "p3"}},
		[]any{6, map[string]any{"l": 0, "p": "p3_"}},
		[]any{9, map[string]any{"hules": []any{map[string]any{"l": 1, "fangzhongjia": 0, "fenpei": []any{float64(-1000), 1000, 0, 0}, "fu": 30, "fanshu": 1, "defen": 1000, "hupai": []any{map[string]any{"name": "断么九", "fanshu": "1"}, map[string]any{"name": "立直", "fanshu": float32(1)}}}}}},
		[]any{18, nil},
	}
	raw := testPack([]any{nil, nil, []any{players}, []any{nil, rules}, []any{[]any{float64(26000), "25000", 25000, float32(24000)}}, map[string]any{"messagelogs": events}})
	// A literal-only LZ4 block in MessagePack-CSharp's type 99 wrapper.
	body := append(testPack(len(raw)), 0xf0)
	for size := len(raw) - 15; ; size -= 255 {
		body = append(body, byte(min(size, 255)))
		if size < 255 {
			break
		}
	}
	body = append(body, raw...)
	return append([]byte{0xc8, byte(len(body) >> 8), byte(len(body)), 99}, body...)
}

func TestHoloFetchAndConvert(t *testing.T) {
	const uuid = "3f3e6b17-d8d9-4f14-b6d9-75e44a9eb55e"
	client := &http.Client{Transport: cityTransport(func(req *http.Request) (*http.Response, error) {
		if req.Method != "GET" || req.URL.Path != "/replay/"+uuid+".rec" || req.Header.Get("Authorization") != "" {
			return nil, fmt.Errorf("unexpected replay request")
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(bytes.NewReader(holoFixture()))}, nil
	})}
	for _, example := range []struct{ site, input, provider string }{
		{"", uuid, "mahjong-soul"},
		{"holojong", uuid, "holojong"},
		{"", uuid + "@1", "holojong"},
		{"", "https://" + holoHost + "/replay/" + uuid + ".rec", "holojong"},
	} {
		site, id, err := identifyReplay(example.site, example.input)
		if err != nil || site != example.provider || id != uuid {
			t.Fatalf("resolve %q: %q %q %v", example.input, site, id, err)
		}
	}
	raw, err := fetchHolo(client, "https://"+holoHost, uuid)
	if err != nil {
		t.Fatal(err)
	}
	mjai, err := inputMJAI(raw)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`"names":["East","South","West","North"]`, `"scores":[24000,26000,25000,25000]`, `"pai":"3p","target":0`} {
		if !bytes.Contains(mjai, []byte(want)) {
			t.Fatalf("missing %s in %s", want, mjai)
		}
	}
	tenhou, err := mjaiToTenhou(mjai)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"断么九(1飜)", "立直(1飜)"} {
		if !bytes.Contains(tenhou, []byte(want)) {
			t.Fatalf("missing %s from Tenhou output", want)
		}
	}
	var doc tenhouRecord
	if err := json.Unmarshal(tenhou, &doc); err != nil || doc.Rule.Display != "四南" || len(doc.Log) != 1 {
		t.Fatalf("invalid editor output: %v, %s", err, tenhou)
	}
	if _, err := inputMJAI(raw[:len(raw)-1]); err == nil {
		t.Fatal("accepted truncated replay")
	}
}

func TestHoloLZ4Match(t *testing.T) {
	out, err := holoLZ4(nil, []byte{0x10, 'A', 1, 0}, 5)
	if err != nil || string(out) != "AAAAA" {
		t.Fatalf("LZ4 match: %q %v", out, err)
	}
	if _, err = holoLZ4(nil, []byte{0, 1, 0}, 4); err == nil {
		t.Fatal("accepted invalid LZ4 offset")
	}
}

func TestHoloIntegerRejectsNonIntegralScores(t *testing.T) {
	for _, value := range []any{0.5, math.NaN(), math.Inf(1), "1000.5", nil} {
		if _, ok := holoInteger(value); ok {
			t.Errorf("accepted invalid score %#v", value)
		}
	}
}

func TestHoloYakuLabels(t *testing.T) {
	for _, tc := range []struct {
		name string
		han  any
		want []string
	}{
		{"国士無双", "**", []string{"国士無双(役満)"}},
		{"連風牌", "2", []string{"場風 東(1飜)", "自風 東(1飜)"}},
		{"三元牌 発", " 1 ", []string{"役牌 發(1飜)"}},
		{"自風牌", 1, []string{"自風 東(1飜)"}},
		{"立直", nil, []string{"立直"}},
	} {
		if got := holoYaku(tc.name, tc.han, "東", "東"); !slices.Equal(got, tc.want) {
			t.Errorf("%s: got %v, want %v", tc.name, got, tc.want)
		}
	}
}
