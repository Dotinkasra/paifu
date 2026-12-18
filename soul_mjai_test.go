package main

import (
	"encoding/json"
	"fmt"
	"slices"
	"testing"
)

func TestSoulGameLengthWhenReplayEndsInEast(t *testing.T) {
	for _, tc := range []struct {
		mode, seats int
		label       string
	}{
		{1, 4, "四東"},
		{2, 4, "四南"},
		{11, 3, "三東"},
		{12, 3, "三南"},
		{0, 4, "四東"},
	} {
		t.Run(fmt.Sprint(tc.mode), func(t *testing.T) {
			players := make([]soulSeat, tc.seats)
			points := make([]int, tc.seats)
			deal := map[string]any{"ju": tc.seats - 1, "dora": "1p", "scores": points}
			for seat := range players {
				players[seat] = soulSeat{Seat: seat, Points: 25000}
				points[seat] = 25000
				size := 13
				if seat == tc.seats-1 {
					size++
				}
				deal[fmt.Sprintf("tiles%d", seat)] = slices.Repeat([]string{"1p"}, size)
			}
			head, err := json.Marshal(map[string]any{
				"result": map[string]any{"players": players},
				"config": map[string]any{"mode": map[string]int{"mode": tc.mode}},
			})
			if err != nil {
				t.Fatal(err)
			}
			round, err := json.Marshal(deal)
			if err != nil {
				t.Fatal(err)
			}
			mjai, err := soulMJAI(replay{Head: head, Records: []replayEvent{
				{Name: ".lq.RecordNewRound", Data: round},
				{Name: ".lq.RecordLiuJu", Data: json.RawMessage(`{"type":1}`)},
			}})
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
			if doc.Rule.Display != tc.label {
				t.Fatalf("got %q; want %q", doc.Rule.Display, tc.label)
			}
		})
	}
}
