package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

type outputOptions struct {
	input, path, format string
}

func recordArgs(args []string, convert bool) (outputOptions, error) {
	opts := outputOptions{format: "mjai", path: "."}
	if convert {
		opts.path = "-"
	}
	for i := 0; i < len(args); i++ {
		arg := args[i]
		key, value, hasValue := strings.Cut(arg, "=")
		switch key {
		case "--output", "--format":
			if !hasValue {
				i++
				if i < len(args) && !strings.HasPrefix(args[i], "--") {
					value = args[i]
				}
			}
			if value == "" {
				return opts, fail(2, "%s requires a value.", key)
			}
			if key == "--output" {
				opts.path = value
			} else {
				opts.format = value
			}
		default:
			if opts.input != "" || (strings.HasPrefix(arg, "-") && !(convert && arg == "-")) {
				return opts, fail(2, "Expected one record input. See command --help.")
			}
			opts.input = arg
		}
	}
	switch opts.format {
	case "mjai", "tenhou":
	case "both":
		if convert || opts.path == "-" {
			return opts, fail(2, "--format both requires fetch with a directory output.")
		}
	default:
		return opts, fail(2, "Unknown format %q. Expected mjai, tenhou or both.", opts.format)
	}
	if !convert && opts.input == "" {
		return opts, fail(2, "A replay URL or ID is required.")
	}
	return opts, nil
}

// Resolve writable paths within the workspace before making a network request.
func recordOutput(path string) (workspace, relative string, err error) {
	workspace, err = workspacePath()
	if err != nil {
		return "", "", fail(9, "Could not locate the work directory.")
	}
	absolute, err := filepath.Abs(path)
	if err != nil {
		return "", "", fail(9, "Could not resolve the output path.")
	}
	relative, err = filepath.Rel(workspace, absolute)
	if err != nil || !filepath.IsLocal(relative) {
		return "", "", fail(9, "Output must be inside the work directory.")
	}
	return workspace, relative, nil
}

func emitRecords(opts outputOptions, stem string, mjai []byte) error {
	var tenhou []byte
	if opts.format != "mjai" {
		var err error
		tenhou, err = mjaiToTenhou(mjai)
		if err != nil {
			return fail(8, "Tenhou editor conversion failed: %v", err)
		}
	}
	if opts.path == "-" {
		data := mjai
		if opts.format == "tenhou" {
			data = tenhou
		}
		if _, err := os.Stdout.Write(data); err != nil {
			return fail(9, "Could not write replay to stdout.")
		}
		return nil
	}
	workspace, path, err := recordOutput(opts.path)
	if err != nil {
		return err
	}
	root, err := os.OpenRoot(workspace)
	if err != nil {
		return fail(9, "Could not open the work directory.")
	}
	defer root.Close()
	write := func(name string, data []byte) error {
		if err := saveOutput(root, name, func(out io.Writer) error {
			_, err := out.Write(data)
			return err
		}); err != nil {
			return err
		}
		fmt.Fprintln(os.Stderr, filepath.Join(workspace, name))
		return nil
	}
	if stem == "" {
		if opts.format == "tenhou" {
			return write(path, tenhou)
		}
		return write(path, mjai)
	}
	if opts.format != "tenhou" {
		if err := write(filepath.Join(path, stem+".mjai"), mjai); err != nil {
			return err
		}
	}
	if opts.format != "mjai" {
		return write(filepath.Join(path, stem+".tenhou.json"), tenhou)
	}
	return nil
}

func runConvert(args []string) error {
	opts, err := recordArgs(args, true)
	if err != nil {
		return err
	}
	var reader io.Reader = os.Stdin
	if opts.input != "" && opts.input != "-" {
		file, err := os.Open(opts.input)
		if err != nil {
			return fail(9, "Could not open input replay.")
		}
		defer file.Close()
		reader = file
	}
	raw, err := io.ReadAll(io.LimitReader(reader, maxBytes+1))
	if err != nil || len(raw) > maxBytes {
		return fail(8, "Could not read replay (limit 16 MiB).")
	}
	mjai, err := inputMJAI(raw)
	if err != nil {
		return fail(8, "Replay conversion failed: %v", err)
	}
	return emitRecords(opts, "", mjai)
}

func inputMJAI(raw []byte) ([]byte, error) {
	raw = bytes.TrimSpace(bytes.TrimPrefix(raw, []byte{0xef, 0xbb, 0xbf}))
	var doc struct {
		Log     json.RawMessage `json:"log"`
		Hands   json.RawMessage `json:"handRecord"`
		Records json.RawMessage `json:"records"`
	}
	if json.Unmarshal(raw, &doc) == nil {
		switch {
		case len(doc.Log) > 0:
			return tenhouToMJAI(raw)
		case len(doc.Hands) > 0:
			return cityMJAI(raw)
		case len(doc.Records) > 0:
			var replay replay
			if err := json.Unmarshal(raw, &replay); err != nil {
				return nil, err
			}
			return soulMJAI(replay)
		}
	}
	rows := bytes.Split(raw, []byte{'\n'})
	for i, row := range rows {
		if len(bytes.TrimSpace(row)) == 0 {
			continue
		}
		var event struct{ Type string }
		if json.Unmarshal(row, &event) != nil || event.Type == "" {
			return nil, fmt.Errorf("invalid MJAI event on line %d", i+1)
		}
	}
	if len(rows) < 2 {
		return nil, fmt.Errorf("expected MJAI JSON Lines or Tenhou editor JSON")
	}
	return append(raw, '\n'), nil
}
