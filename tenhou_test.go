package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestEditorRoundTripSanma(t *testing.T) {
	hand := []string{"1m", "9m", "1p", "2p", "3p", "4p", "5pr", "6p", "7p", "8p", "9p", "E", "N"}
	lines := []mjaiEvent{
		{"type": "start_game", "names": []string{"East", "South", "West"}},
		{"type": "start_kyoku", "kyoku": 1, "bakaze": "S", "oya": 0, "scores": []int{35000, 35000, 35000},
			"honba": 0, "kyotaku": 0, "dora_marker": "C", "tehais": [][]string{hand, hand, hand}},
		{"type": "tsumo", "actor": 0, "pai": "1s"},
		{"type": "kita", "actor": 0, "pai": "N"},
		{"type": "tsumo", "actor": 0, "pai": "5sr"},
		{"type": "reach", "actor": 0},
		{"type": "dahai", "actor": 0, "pai": "5sr", "tsumogiri": true},
		{"type": "reach_accepted", "actor": 0},
		{"type": "ryukyoku", "reason": "exhaustive_draw", "deltas": []int{3000, -1500, -1500}},
		{"type": "end_kyoku"},
		{"type": "end_game", "scores": []int{38000, 33500, 33500}},
	}
	var mjai bytes.Buffer
	encoder := json.NewEncoder(&mjai)
	for _, event := range lines {
		if err := encoder.Encode(event); err != nil {
			t.Fatal(err)
		}
	}
	editor, err := mjaiToTenhou(mjai.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	var header tenhouRecord
	if err := json.Unmarshal(editor, &header); err != nil || (header.Rule.Display != "三南" || header.Rating != "PF3") {
		t.Fatalf("unexpected hanchan label %q: %v", header.Rule.Display, err)
	}
	var doc editorInput
	if err := json.Unmarshal(editor, &doc); err != nil {
		t.Fatal(err)
	}
	row := doc.Log[0]
	if len(row) != 17 || string(row[0]) != "[4,0,0]" || string(row[6]) != `["f44","r60"]` {
		t.Fatalf("unexpected editor round header or actions: %s, %s", row[0], row[6])
	}
	roundtrip, err := tenhouToMJAI(editor)
	if err != nil {
		t.Fatal(err)
	}
	var types []string
	for _, row := range bytes.Split(bytes.TrimSpace(roundtrip), []byte{'\n'}) {
		var got mjaiLine
		if err := json.Unmarshal(row, &got); err != nil {
			t.Fatal(err)
		}
		types = append(types, got.Type)
		if got.Type == "dahai" && (got.Pai != "5sr" || !got.Tsumogiri) {
			t.Fatalf("discard changed after conversion: %+v", got)
		}
		if got.Type == "end_game" && !slices.Equal(got.Scores, []int{38000, 33500, 33500}) {
			t.Fatalf("final scores changed: %v", got.Scores)
		}
	}
	for i, got := range types {
		if got != lines[i]["type"] {
			t.Fatalf("event order changed: %v", types)
		}
	}
	dir := t.TempDir()
	if err := emitRecords(outputOptions{format: "both", path: dir}, "sample", mjai.Bytes()); err != nil {
		t.Fatal(err)
	}
	for name, want := range map[string][]byte{"sample.mjai": mjai.Bytes(), "sample.tenhou.json": editor} {
		got, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil || !bytes.Equal(got, want) {
			t.Fatalf("incorrect dual output for %s: %v", name, err)
		}
	}
}

func TestEditorCallPositions(t *testing.T) {
	for _, sample := range []struct {
		text         string
		seats, actor int
		target       int
	}{
		{"c313233", 4, 0, 3},
		{"p151551", 4, 1, 0},
		{"15p5115", 4, 1, 3},
		{"1515p51", 4, 1, 2},
		{"11m111111", 4, 0, 2},
		{"111111m11", 4, 0, 1},
		{"222222m22", 3, 0, 1},
		{"22m222222", 3, 0, 2},
		{"22p2222", 3, 2, 0},
	} {
		meld, err := parseEditorMeld(sample.text)
		if err != nil {
			t.Fatal(err)
		}
		target, ok := meld.target(sample.actor, sample.seats, false)
		if !ok || target != sample.target || meld.String() != sample.text {
			t.Errorf("%q: target = %d, ok = %v", sample.text, target, ok)
		}
	}
}
