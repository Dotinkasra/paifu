package main

import (
	"encoding/json"
	"testing"

	"google.golang.org/protobuf/reflect/protoreflect"
)

func TestReplayID(t *testing.T) {
	id := "261122-65ce8b2e-fadb-4c0b-ae1f-09777d473357"
	got, err := replayID("https://game.mahjongsoul.com/?paipu=" + id + "_a123_2")
	if err != nil || got != id {
		t.Fatalf("replayID = %q, %v", got, err)
	}
	if _, err := replayID("https://example.com/?paipu=" + id); status(err) != 2 {
		t.Fatalf("unexpected error for a non-JP URL: %v", err)
	}
}

func TestDecodeReplay(t *testing.T) {
	schema, err := protocol()
	if err != nil {
		t.Fatal(err)
	}
	descriptor := func(name string) protoreflect.MessageDescriptor {
		return schema.Messages().ByName(protoreflect.Name(name))
	}
	wire := func(name string, values map[string]any) []byte {
		t.Helper()
		data, err := encode(descriptor(name), values)
		if err != nil {
			t.Fatal(err)
		}
		return data
	}
	event := wire("Wrapper", map[string]any{
		"name": ".lq.RecordDiscardTile",
		"data": wire("RecordDiscardTile", map[string]any{"seat": 1, "tile": "2m"}),
	})
	reply, err := decode(descriptor("ResGameRecord"), wire("ResGameRecord", map[string]any{
		"head": map[string]any{"result": map[string]any{"players": []map[string]any{{"seat": 1, "part_point_1": 25000}}}},
	}))
	if err != nil {
		t.Fatal(err)
	}
	for _, input := range []map[string]any{
		{"records": [][]byte{event}},
		{"version": 210715, "actions": []map[string]any{{"type": 1, "result": event}}},
	} {
		body := wire("Wrapper", map[string]any{"name": ".lq.GameDetailRecords", "data": wire("GameDetailRecords", input)})
		record, err := decodeReplay(schema, reply, body)
		if err != nil || len(record.Records) != 1 {
			t.Fatalf("decoding failed: %v", err)
		}
		var data struct {
			Seat int
			Tile string
		}
		row := record.Records[0]
		if err := json.Unmarshal(row.Data, &data); err != nil || data.Seat != 1 || data.Tile != "2m" {
			t.Fatalf("invalid decoded event: %s", row.Data)
		}
		if row.Name != ".lq.RecordDiscardTile" || !json.Valid(record.Head) {
			t.Fatal("invalid replay document")
		}
	}
}
