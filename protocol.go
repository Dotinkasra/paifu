package main

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"strings"

	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protodesc"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/types/descriptorpb"
	"google.golang.org/protobuf/types/dynamicpb"
)

//go:embed protocol.pb
var schema []byte

type message = *dynamicpb.Message

func protocol() (protoreflect.FileDescriptor, error) {
	var descriptor descriptorpb.FileDescriptorProto
	if err := proto.Unmarshal(schema, &descriptor); err != nil {
		return nil, err
	}
	return protodesc.NewFile(&descriptor, nil)
}

func field(m protoreflect.Message, name string) protoreflect.Value {
	return m.Get(m.Descriptor().Fields().ByName(protoreflect.Name(name)))
}

func encode(d protoreflect.MessageDescriptor, values map[string]any) ([]byte, error) {
	body, err := json.Marshal(values)
	if err != nil {
		return nil, err
	}
	m := dynamicpb.NewMessage(d)
	if err := protojson.Unmarshal(body, m); err != nil {
		return nil, err
	}
	return proto.Marshal(m)
}

func decode(d protoreflect.MessageDescriptor, body []byte) (message, error) {
	m := dynamicpb.NewMessage(d)
	return m, proto.Unmarshal(body, m)
}

type replayEvent struct {
	Name string          `json:"name"`
	Data json.RawMessage `json:"data"`
}

type replay struct {
	Head    json.RawMessage `json:"head"`
	Records []replayEvent   `json:"records"`
}

func decodeReplay(schema protoreflect.FileDescriptor, response message, body []byte) (replay, error) {
	var result replay
	head := response.Descriptor().Fields().ByName("head")
	if !response.Has(head) {
		return result, fmt.Errorf("replay has no metadata")
	}
	options := protojson.MarshalOptions{UseProtoNames: true, UseEnumNumbers: true, EmitDefaultValues: true}
	raw, err := options.Marshal(response.Get(head).Message().Interface())
	if err != nil {
		return result, err
	}
	result.Head = raw
	wrapper := schema.Messages().ByName("Wrapper")
	envelope, err := decode(wrapper, body)
	if err != nil || field(envelope, "name").String() != ".lq.GameDetailRecords" {
		return result, fmt.Errorf("invalid GameDetailRecords wrapper")
	}
	details, err := decode(schema.Messages().ByName("GameDetailRecords"), field(envelope, "data").Bytes())
	if err != nil {
		return result, err
	}
	version := field(details, "version").Uint()
	var events [][]byte
	switch version {
	case 0:
		records := field(details, "records").List()
		for i := 0; i < records.Len(); i++ {
			events = append(events, records.Get(i).Bytes())
		}
	case 210715:
		actions := field(details, "actions").List()
		for i := 0; i < actions.Len(); i++ {
			action := actions.Get(i).Message()
			if field(action, "type").Uint() == 1 {
				events = append(events, field(action, "result").Bytes())
			}
		}
	default:
		return result, fmt.Errorf("unsupported replay version %d", version)
	}
	if len(events) == 0 {
		return result, fmt.Errorf("replay has no recorded events")
	}
	result.Records = make([]replayEvent, 0, len(events))
	for _, event := range events {
		item, err := decode(wrapper, event)
		if err != nil {
			return result, err
		}
		name := field(item, "name").String()
		short, ok := strings.CutPrefix(name, ".lq.")
		desc := schema.Messages().ByName(protoreflect.Name(short))
		if !ok || !strings.HasPrefix(short, "Record") || desc == nil {
			return result, fmt.Errorf("unrecognized replay event")
		}
		msg, err := decode(desc, field(item, "data").Bytes())
		if err != nil {
			return result, err
		}
		payload, err := options.Marshal(msg)
		if err != nil {
			return result, err
		}
		result.Records = append(result.Records, replayEvent{name, payload})
	}
	return result, nil
}
