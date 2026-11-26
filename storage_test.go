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
	if err != nil || s.config != override || s.state == defaults.state || filepath.Base(s.state) != "session.json" {
		t.Fatalf("unexpected storage paths: %v, %v", s, err)
	}
	if err := s.init(); err != nil {
		t.Fatal(err)
	}
	body, err := os.ReadFile(override)
	if err != nil {
		t.Fatal(err)
	}
	var template authDocument
	if json.Unmarshal(body, &template) != nil || len(template.Sites) != 2 || template.Sites["mahjong-soul"] == nil || template.Sites["riichi-city"] == nil {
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
	if err != nil || migrate != noMigration || loaded.Access != "cached" {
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

func TestSessionIdentityAndLegacyCache(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("PAIFU_STATE_DIR", filepath.Join(dir, "state"))
	first, err := storage(filepath.Join(dir, "first.json"))
	if err != nil {
		t.Fatal(err)
	}
	second, err := storage(filepath.Join(dir, "second.json"))
	if err != nil || first.state == second.state {
		t.Fatalf("distinct configs must have distinct sessions: %v", err)
	}
	creds := credentials{UID: "test", Token: "fake"}
	for _, path := range []string{first.config, second.config} {
		if err := savePrivateJSON(path, creds); err != nil {
			t.Fatal(err)
		}
	}
	alias := filepath.Join(dir, "alias.json")
	if err := os.Symlink(first.config, alias); err != nil {
		t.Fatal(err)
	}
	aliased, err := storage(alias)
	if err != nil || aliased != first {
		t.Fatalf("alias must reuse the same session: %v", err)
	}
	if err := savePrivateJSON(first.legacyState, session{credentialID(creds), "legacy"}); err != nil {
		t.Fatal(err)
	}
	if loaded, migrate, err := first.load(); err != nil || migrate != sharedSession || loaded.Access != "legacy" {
		t.Fatalf("expected legacy cache migration: %v", err)
	}
	if err := savePrivateJSON(first.state, session{credentialID(creds), "first"}); err != nil {
		t.Fatal(err)
	}
	if err := savePrivateJSON(second.state, session{credentialID(creds), "second"}); err != nil {
		t.Fatal(err)
	}
	for store, want := range map[authStorage]string{first: "first", second: "second"} {
		if loaded, migrate, err := store.load(); err != nil || migrate != noMigration || loaded.Access != want {
			t.Fatalf("expected independent cache %q: %v", want, err)
		}
	}
}

func TestUnifiedConfigMigrationPreservesBothSites(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("PAIFU_CONFIG_DIR", dir)
	t.Setenv("PAIFU_STATE_DIR", filepath.Join(dir, "state"))
	soul, err := storage("")
	if err != nil {
		t.Fatal(err)
	}
	city, err := storageForSite("", "riichi-city")
	if err != nil || soul.config != city.config || soul.state == city.state {
		t.Fatalf("expected shared config with separate sessions: %v", err)
	}
	oldSoul := legacySoulConfig{credentials: credentials{UID: "fake-uid", Token: "fake-token"}, Access: "old-access"}
	oldCity := cityCredentials{Email: "test@example.invalid", Password: "test-password", Version: cityVersion}
	if err := savePrivateJSON(soul.config, oldSoul); err != nil {
		t.Fatal(err)
	}
	if err := savePrivateJSON(city.legacyCity, oldCity); err != nil {
		t.Fatal(err)
	}
	if err := soul.migrateConfig(); err != nil {
		t.Fatal(err)
	}
	if loaded, _, err := soul.load(); err != nil || loaded.UID != oldSoul.UID || loaded.Access != oldSoul.Access {
		t.Fatalf("Mahjong Soul migration failed: %v", err)
	}
	if err := soul.writeSite("mahjong-soul", credentials{UID: "new-uid", Token: "new-token"}); err != nil {
		t.Fatal(err)
	}
	if err := soul.migrateConfig(); err != nil {
		t.Fatal(err)
	}
	var loaded cityCredentials
	if unified, err := readSite(city.config, "riichi-city", &loaded); err != nil || !unified || loaded != oldCity {
		t.Fatalf("Riichi City config changed: %v", err)
	}
	if updated, _, err := soul.load(); err != nil || updated.UID != "new-uid" || updated.Access != "" {
		t.Fatalf("session reused after account change: %v", err)
	}
}
