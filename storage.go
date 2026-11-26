package main

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

type authStorage struct {
	config          string
	state           string
	legacyState     string
	legacyCity      string
	legacyCityState string
}

func canonicalPath(path string) (string, error) {
	resolved, err := filepath.EvalSymlinks(path)
	if err == nil || !errors.Is(err, os.ErrNotExist) {
		return resolved, err
	}
	parent, err := canonicalPath(filepath.Dir(path))
	if err != nil {
		return "", err
	}
	return filepath.Join(parent, filepath.Base(path)), nil
}

func storage(configOverride string) (authStorage, error) {
	return storageForSite(configOverride, "mahjong-soul")
}

func storageForSite(configOverride, site string) (authStorage, error) {
	home, homeErr := os.UserHomeDir()
	dir := func(override, xdg, fallback string) (string, error) {
		if path := os.Getenv(override); path != "" {
			return filepath.Abs(path)
		}
		if path := os.Getenv(xdg); filepath.IsAbs(path) {
			return filepath.Join(path, "paifu"), nil
		}
		if homeErr != nil {
			return "", homeErr
		}
		return filepath.Join(home, fallback, "paifu"), nil
	}
	var config string
	var err error
	if configOverride != "" {
		config, err = filepath.Abs(configOverride)
	} else {
		config, err = dir("PAIFU_CONFIG_DIR", "XDG_CONFIG_HOME", ".config")
		config = filepath.Join(config, "auth.json")
	}
	if err != nil {
		return authStorage{}, fail(9, "Could not resolve the credential file path.")
	}
	config, err = canonicalPath(config)
	if err != nil {
		return authStorage{}, fail(9, "Could not resolve the credential file path.")
	}
	state, err := dir("PAIFU_STATE_DIR", "XDG_STATE_HOME", ".local/state")
	if err != nil {
		return authStorage{}, fail(9, "Could not resolve the session directory.")
	}
	legacy := filepath.Join(state, "session.json")
	var legacyCity, legacyCityState string
	if configOverride == "" {
		legacyCity, err = canonicalPath(filepath.Join(filepath.Dir(config), "riichi-city.json"))
		if err != nil {
			return authStorage{}, fail(9, "Could not resolve the legacy Riichi City config path.")
		}
		legacyKey := fmt.Sprintf("%x", sha256.Sum256([]byte(legacyCity)))
		legacyCityState = filepath.Join(state, "riichi-city", "sessions", legacyKey, "session.json")
	}
	key := fmt.Sprintf("%x", sha256.Sum256([]byte(config)))
	if site == "riichi-city" {
		state = filepath.Join(state, site)
	}
	state = filepath.Join(state, "sessions", key, "session.json")
	if config == state || config == legacy {
		return authStorage{}, fail(9, "Credential and session files must have separate paths.")
	}
	return authStorage{config, state, legacy, legacyCity, legacyCityState}, nil
}

type migration int

const (
	noMigration migration = iota
	sharedSession
	combinedConfig
)

type session struct {
	CredentialID string `json:"credential_id"`
	Access       string `json:"access_token"`
}

func credentialID(creds credentials) string {
	return fmt.Sprintf("%x", sha256.Sum256(fmt.Appendf(nil, "%q:%q", creds.UID, creds.Token)))
}

func readPrivateJSON(path string, target any) error {
	info, err := os.Lstat(path)
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() || info.Mode().Perm()&0077 != 0 {
		return errors.New("expected a private regular file")
	}
	in, err := os.Open(path)
	if err != nil {
		return err
	}
	defer in.Close()
	return json.NewDecoder(io.LimitReader(in, 65536)).Decode(target)
}

func (s authStorage) load() (credentials, migration, error) {
	var old legacySoulConfig
	unified, err := readSite(s.config, "mahjong-soul", &old)
	if err != nil {
		return credentials{}, noMigration, fail(3, "Could not read credentials at %s. Use init or auth and check file permissions.", s.config)
	}
	creds, err := validateCredentials(old.credentials)
	if err != nil {
		return credentials{}, noMigration, err
	}
	migrate := noMigration
	if !unified && old.Access != "" {
		migrate = combinedConfig
	}
	id := credentialID(creds)
	var cached session
	err = readPrivateJSON(s.state, &cached)
	if err == nil && cached.CredentialID == id {
		creds.Access = cached.Access
	} else if errors.Is(err, os.ErrNotExist) {
		if !unified {
			creds.Access = old.Access
		}
		if readPrivateJSON(s.legacyState, &cached) == nil && cached.CredentialID == id && cached.Access != "" {
			creds.Access = cached.Access
			if migrate == noMigration {
				migrate = sharedSession
			}
		}
	}
	return creds, migrate, nil
}

func savePrivateJSON(path string, value any) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return fail(9, "Could not create the storage directory.")
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return fail(9, "Could not open the storage directory.")
	}
	defer root.Close()
	return saveJSON(root, filepath.Base(path), value)
}

func (s authStorage) init() error {
	return s.initTemplate(authTemplate())
}

func (s authStorage) initTemplate(template any) error {
	lock, err := s.lockConfig()
	if err != nil {
		return err
	}
	defer lock.Close()
	out, err := os.OpenFile(s.config, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if errors.Is(err, os.ErrExist) {
		return fail(9, "Credential file already exists at %s.", s.config)
	}
	if err != nil {
		return fail(9, "Could not create the credential template.")
	}
	writeErr := writeJSON(out, template)
	if closeErr := out.Close(); writeErr != nil || closeErr != nil {
		return fail(9, "Could not write the credential template.")
	}
	fmt.Fprintln(os.Stderr, s.config)
	return nil
}
