package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestCredentialTemplateAndSession(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("PAIFU_CONFIG_DIR", "")
	t.Setenv("PAIFU_STATE_DIR", "")
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(dir, "config"))
	t.Setenv("XDG_STATE_HOME", filepath.Join(dir, "state"))
	defaults, err := storage("")
	if err != nil || defaults.config != filepath.Join(dir, "config", "paifu", "auth.json") {
		t.Fatalf("unexpected storage path: %v, %v", defaults, err)
	}
	override := filepath.Join(dir, "other", "my-account.json")
	s, err := storage(override)
	if err != nil || s.config != override || s.state != filepath.Join(dir, "state", "paifu", "session.json") {
		t.Fatalf("unexpected storage paths: %v, %v", s, err)
	}
	if err := s.init(); err != nil {
		t.Fatal(err)
	}
	body, err := os.ReadFile(override)
	if err != nil {
		t.Fatal(err)
	}
	var template map[string]string
	if json.Unmarshal(body, &template) != nil || len(template) != 2 || template["uid"] != "" || template["token"] != "" {
		t.Fatalf("unexpected template: %s", body)
	}
	creds := credentials{UID: "test", Token: "fake", Access: "mock"}
	if err := savePrivateJSON(s.config, creds); err != nil {
		t.Fatal(err)
	}
	if err := s.init(); err == nil {
		t.Fatal("init must preserve a configured account")
	}
	if err := savePrivateJSON(s.state, session{credentialID(creds), "cached"}); err != nil {
		t.Fatal(err)
	}
	loaded, migrate, err := s.load()
	if err != nil || migrate || loaded.Access != "cached" {
		t.Fatalf("expected a separate cached session: %v", err)
	}
	creds.Token = "new"
	if err := savePrivateJSON(s.config, creds); err != nil {
		t.Fatal(err)
	}
	if loaded, _, err := s.load(); err != nil || loaded.Access != "" {
		t.Fatalf("session reused after replacement credential: %v", err)
	}
	for _, path := range []string{s.config, s.state} {
		if info, err := os.Stat(path); err != nil || info.Mode().Perm() != 0600 {
			t.Fatalf("expected mode 0600: %s", path)
		}
	}
}
