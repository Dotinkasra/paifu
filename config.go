package main

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"syscall"
)

const cityVersion = "2.0.6.31622"

type authDocument struct {
	Sites map[string]json.RawMessage `json:"sites"`
}

type legacySoulConfig struct {
	credentials
	Access string `json:"access_token"`
}

func (d authDocument) set(site string, value any) error {
	raw, err := json.Marshal(value)
	if err == nil {
		d.Sites[site] = raw
	}
	return err
}

func authTemplate() authDocument {
	d := authDocument{Sites: make(map[string]json.RawMessage)}
	d.set("mahjong-soul", credentials{})
	d.set("riichi-city", cityCredentials{Version: cityVersion})
	return d
}

// A flat credential file remains readable when explicitly selected with --config.
func readSite(path, site string, target any) (unified bool, err error) {
	var raw json.RawMessage
	if err := readPrivateJSON(path, &raw); err != nil {
		return false, err
	}
	var doc authDocument
	if err := json.Unmarshal(raw, &doc); err != nil {
		return false, err
	}
	if doc.Sites != nil {
		raw = doc.Sites[site]
		if raw == nil {
			return true, os.ErrNotExist
		}
	}
	return doc.Sites != nil, json.Unmarshal(raw, target)
}

func (s authStorage) document() (authDocument, bool, error) {
	var raw json.RawMessage
	err := readPrivateJSON(s.config, &raw)
	if errors.Is(err, os.ErrNotExist) {
		return authTemplate(), false, nil
	}
	if err != nil {
		return authDocument{}, false, fail(9, "Could not read private config at %s.", s.config)
	}
	var doc authDocument
	if err := json.Unmarshal(raw, &doc); err != nil {
		return doc, false, fail(9, "Invalid auth config at %s.", s.config)
	}
	if doc.Sites != nil {
		return doc, true, nil
	}
	doc = authTemplate()
	var soul legacySoulConfig
	var city cityCredentials
	if json.Unmarshal(raw, &soul) != nil || json.Unmarshal(raw, &city) != nil {
		return doc, false, fail(9, "Invalid legacy auth config at %s.", s.config)
	}
	switch {
	case soul.UID != "" || soul.Token != "":
		doc.set("mahjong-soul", soul.credentials)
		if creds, err := validateCredentials(soul.credentials); err == nil && soul.Access != "" {
			var current session
			if readPrivateJSON(s.state, &current) != nil || current.CredentialID != credentialID(creds) || current.Access == "" {
				if err := savePrivateJSON(s.state, session{credentialID(creds), soul.Access}); err != nil {
					return doc, false, err
				}
			}
		}
	case city.Email != "" || city.Password != "" || city.Version != "":
		doc.set("riichi-city", city)
	}
	return doc, false, nil
}

func (s authStorage) absorbLegacyCity(doc authDocument) error {
	if s.legacyCity == "" || s.legacyCity == s.config {
		return nil
	}
	var city cityCredentials
	if err := readPrivateJSON(s.legacyCity, &city); errors.Is(err, os.ErrNotExist) {
		return nil
	} else if err != nil {
		return fail(9, "Could not read legacy Riichi City config at %s.", s.legacyCity)
	}
	return doc.set("riichi-city", city)
}

func (s authStorage) lockConfig() (*os.File, error) {
	if err := os.MkdirAll(filepath.Dir(s.config), 0700); err != nil {
		return nil, fail(9, "Could not create the config directory.")
	}
	lock, err := os.OpenFile(s.config+".lock", os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		return nil, fail(9, "Could not open the config lock.")
	}
	if err := syscall.Flock(int(lock.Fd()), syscall.LOCK_EX); err != nil {
		lock.Close()
		return nil, fail(9, "Could not lock the config.")
	}
	return lock, nil
}

func (s authStorage) writeSite(site string, creds any) error {
	lock, err := s.lockConfig()
	if err != nil {
		return err
	}
	defer lock.Close()
	doc, unified, err := s.document()
	if err != nil {
		return err
	}
	if !unified {
		if err := s.absorbLegacyCity(doc); err != nil {
			return err
		}
	}
	if err := doc.set(site, creds); err != nil {
		return err
	}
	return savePrivateJSON(s.config, doc)
}

func (s authStorage) migrateConfig() error {
	lock, err := s.lockConfig()
	if err != nil {
		return err
	}
	defer lock.Close()
	doc, unified, err := s.document()
	if err != nil || unified {
		return err
	}
	if err := s.absorbLegacyCity(doc); err != nil {
		return err
	}
	return savePrivateJSON(s.config, doc)
}
