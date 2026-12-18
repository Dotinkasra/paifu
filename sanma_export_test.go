package main

import (
	"bytes"
	"encoding/json"
	"testing"
)

func TestSanmaProviderTenhouCallDirections(t *testing.T) {
	for _, tc := range []struct {
		name string
		raw  []byte
	}{
		{"holojong", holoSanmaExportFixture()},
		{"riichi-city", citySanmaExportFixture(t)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			mjai, err := inputMJAI(tc.raw)
			if err != nil {
				t.Fatal(err)
			}
			raw, err := mjaiToTenhou(mjai)
			if err != nil {
				t.Fatal(err)
			}
			var doc tenhouRecord
			if err := json.Unmarshal(raw, &doc); err != nil {
				t.Fatal(err)
			}
			if doc.Rating != "PF3" || doc.Rule.Display != "三南" || !bytes.Contains(raw, []byte(`"45p4545"`)) || !bytes.Contains(raw, []byte(`"f44"`)) {
				t.Fatalf("missing four-slot pon direction, north extraction, or sanma metadata: %s", raw)
			}
			roundtrip, err := tenhouToMJAI(raw)
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Contains(roundtrip, []byte(`"actor":0,"consumed":["P","P"],"pai":"P","target":2,"type":"pon"`)) {
				t.Fatal("pon source changed after conversion")
			}
		})
	}
}

func holoSanmaExportFixture() []byte {
	rules := make([]any, 15)
	rules[1], rules[14] = 3, 2
	hands := []any{"p123456789z4455", "s123456789z1122", "m19p111z33355567"}
	events := []any{
		[]any{2, map[string]any{"zhuangfeng": 1, "jushu": 0, "defen": []any{35000, 35000, 35000}, "shoupai": hands, "baopai": "s1"}},
		[]any{3, map[string]any{"l": 0, "p": "p9"}},
		[]any{19, map[string]any{"l": 0, "m": "z4"}},
		[]any{5, map[string]any{"l": 0, "p": "p8"}},
		[]any{6, map[string]any{"l": 0, "p": "p8_"}},
		[]any{3, map[string]any{"l": 1, "p": "p7"}},
		[]any{6, map[string]any{"l": 1, "p": "p7_"}},
		[]any{3, map[string]any{"l": 2, "p": "p6"}},
		[]any{6, map[string]any{"l": 2, "p": "z5"}},
		[]any{7, map[string]any{"l": 0, "m": "z555="}},
		[]any{6, map[string]any{"l": 0, "p": "p1"}},
		[]any{9, map[string]any{"hules": []any{map[string]any{
			"l": 1, "fangzhongjia": 0, "fenpei": []any{-1000, 1000, 0}, "fu": 30, "fanshu": 1, "defen": 1000,
		}}}},
	}
	// No player names are needed to exercise seat mapping.
	return testPack([]any{nil, nil, nil, []any{nil, rules}, []any{[]any{34000, 36000, 35000}}, map[string]any{"messagelogs": events}})
}

func citySanmaExportFixture(t *testing.T) []byte {
	t.Helper()
	var hand cityRound
	add := func(tag, user int, data any) {
		t.Helper()
		raw, err := json.Marshal(data)
		if err != nil {
			t.Fatal(err)
		}
		hand.Events = append(hand.Events, cityEvent{Type: tag, User: int64(user), Data: raw})
	}
	hands := [][]int{
		{1, 2, 3, 4, 5, 6, 7, 8, 9, 97, 97, 113, 113, 9},
		{17, 18, 19, 20, 21, 22, 23, 24, 25, 49, 49, 65, 65},
		{33, 41, 1, 1, 1, 81, 81, 81, 113, 129, 145, 18, 19},
	}
	users := []map[string]int{{"user_id": 1, "hand_points": 35000}, {"user_id": 2, "hand_points": 35000}, {"user_id": 3, "hand_points": 35000}}
	for seat, tiles := range hands {
		hand.Players = append(hand.Players, cityPlayer{ID: int64(seat + 1), Position: seat})
		add(1, seat+1, map[string]any{"hand_cards": tiles, "dealer_pos": 0, "quan_feng": 65, "chang_ci": 1, "bao_pai_card": 17, "user_info_list": users})
	}
	add(4, 1, map[string]int{"action": 13, "card": 97})
	add(2, 1, map[string]int{"in_card": 8})
	add(4, 1, map[string]int{"action": 11, "card": 8})
	add(2, 2, map[string]int{"in_card": 7})
	add(4, 2, map[string]int{"action": 11, "card": 7})
	add(2, 3, map[string]int{"in_card": 6})
	add(4, 3, map[string]int{"action": 11, "card": 113})
	add(4, 1, map[string]any{"action": 5, "card": 113, "group_cards": []int{113, 113}})
	add(4, 1, map[string]int{"action": 11, "card": 1})
	add(4, 2, map[string]int{"action": 7, "card": 1})
	add(5, 1, map[string]any{
		"end_type": 0, "win_info": []map[string]int{{"user_id": 2, "all_point": 1000}},
		"user_profit": []map[string]int{{"user_id": 1, "user_point": 34000}, {"user_id": 2, "user_point": 36000}, {"user_id": 3, "user_point": 35000}},
	})
	raw, err := json.Marshal(map[string]any{"playerCount": 3, "handRecord": []cityRound{hand}})
	if err != nil {
		t.Fatal(err)
	}
	return raw
}
