package main

import (
	"bufio"
	"errors"
	"io"
	"os"
	"strings"

	"golang.org/x/term"
)

func selectReplay(site, input string) (string, string, error) {
	if input == "" || input == "-" {
		if input == "" && term.IsTerminal(int(os.Stdin.Fd())) {
			return "", "", fail(2, "Pass a replay URL or ID, or use - to read it from stdin.")
		}
		const maxInput = 4096
		line, err := bufio.NewReaderSize(os.Stdin, maxInput).ReadSlice('\n')
		if err != nil && !errors.Is(err, io.EOF) {
			return "", "", fail(2, "Could not read a replay URL or ID from stdin (limit 4096 bytes).")
		}
		input = string(line)
	}
	return identifyReplay(site, strings.TrimSpace(input))
}

func identifyReplay(site, input string) (string, string, error) {
	if input == "" {
		return "", "", fail(2, "A replay URL or ID is required.")
	}
	if site == "" || site == "holojong" {
		id, distinct, err := holoReplayID(input)
		if site == "holojong" || distinct {
			return "holojong", id, err
		}
	}
	if (site == "" || site == "riichi-city") && cityID.MatchString(input) {
		id, _, _ := strings.Cut(input, "@")
		return "riichi-city", id, nil
	}
	if site == "riichi-city" {
		return "", "", fail(2, "Expected a Riichi City record ID, optionally followed by @0 through @3.")
	}
	id, err := replayID(input)
	if err != nil {
		if site == "" {
			return "", "", fail(2, "Could not identify the site. Pass a Mahjong Soul JP replay URL or UUID, a Riichi City record ID, or a Holojong replay URL or UUID@seat.")
		}
		return "", "", err
	}
	return "mahjong-soul", id, nil
}
