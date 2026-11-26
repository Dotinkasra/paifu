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
	config string
	state  string
}

func storage(configOverride string) (authStorage, error) {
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
	state, err := dir("PAIFU_STATE_DIR", "XDG_STATE_HOME", ".local/state")
	if err != nil {
		return authStorage{}, fail(9, "Could not resolve the session directory.")
	}
	state = filepath.Join(state, "session.json")
	if config == state {
		return authStorage{}, fail(9, "Credential and session files must have separate paths.")
	}
	return authStorage{config, state}, nil
}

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

func (s authStorage) load() (credentials, bool, error) {
	var old struct {
		credentials
		Access string `json:"access_token"`
	}
	if err := readPrivateJSON(s.config, &old); err != nil {
		return credentials{}, false, fail(3, "Could not read credentials at %s. Use init or auth and check file permissions.", s.config)
	}
	creds, err := validateCredentials(old.credentials)
	if err != nil {
		return credentials{}, false, err
	}
	var cached session
	if readPrivateJSON(s.state, &cached) == nil && cached.CredentialID == credentialID(creds) {
		creds.Access = cached.Access
	} else {
		creds.Access = old.Access
	}
	return creds, old.Access != "", nil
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
	if err := os.MkdirAll(filepath.Dir(s.config), 0700); err != nil {
		return fail(9, "Could not create the config directory.")
	}
	out, err := os.OpenFile(s.config, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if errors.Is(err, os.ErrExist) {
		return fail(9, "Credential file already exists at %s.", s.config)
	}
	if err != nil {
		return fail(9, "Could not create the credential template.")
	}
	writeErr := writeJSON(out, credentials{})
	if closeErr := out.Close(); writeErr != nil || closeErr != nil {
		return fail(9, "Could not write the credential template.")
	}
	fmt.Fprintln(os.Stderr, s.config)
	return nil
}
