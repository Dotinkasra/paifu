package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"slices"
	"strings"
)

// Discover credentials without migrating the document or contacting a provider.
func configuredSites(config string) ([]string, error) {
	store, err := storage(config)
	if err != nil {
		return nil, err
	}
	var doc authDocument
	err = readPrivateJSON(store.config, &doc)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, fail(3, "Could not read private config at %s.", store.config)
	}
	var providers []string
	if doc.Sites == nil {
		var soul legacySoulConfig
		if err == nil {
			if err := readPrivateJSON(store.config, &soul); err != nil {
				return nil, fail(3, "Invalid legacy auth config.")
			}
		}
		if strings.TrimSpace(soul.UID) != "" || strings.TrimSpace(soul.Token) != "" {
			providers = append(providers, "mahjong-soul")
		}
		var city cityCredentials
		_, err := readSite(store.config, "riichi-city", &city)
		if err != nil && !errors.Is(err, os.ErrNotExist) {
			return nil, fail(3, "Invalid legacy auth config.")
		}
		if city.Email == "" && city.Password == "" && store.legacyCity != "" {
			if err := readPrivateJSON(store.legacyCity, &city); err != nil && !errors.Is(err, os.ErrNotExist) {
				return nil, fail(3, "Could not read legacy Riichi City config at %s.", store.legacyCity)
			}
		}
		if strings.TrimSpace(city.Email) != "" || city.Password != "" {
			providers = append(providers, "riichi-city")
		}
		return providers, nil
	}
	for _, provider := range slices.Sorted(maps.Keys(doc.Sites)) {
		raw := doc.Sites[provider]
		switch provider {
		case "mahjong-soul":
			var creds credentials
			if json.Unmarshal(raw, &creds) == nil && strings.TrimSpace(creds.UID) == "" && strings.TrimSpace(creds.Token) == "" {
				continue
			}
		case "riichi-city":
			var creds cityCredentials
			if json.Unmarshal(raw, &creds) == nil && strings.TrimSpace(creds.Email) == "" && creds.Password == "" {
				continue
			}
		}
		providers = append(providers, provider)
	}
	return providers, nil
}

func checkConfiguredSites(config string, check func(string) error) error {
	providers, err := configuredSites(config)
	if err != nil {
		return err
	}
	if len(providers) == 0 {
		return fail(3, "No sites have credentials configured. Use paifu init or edit your auth JSON.")
	}
	var failures int
	var first error
	for _, provider := range providers {
		fmt.Fprintf(os.Stderr, "Checking %q...\n", provider)
		if err := check(provider); err != nil {
			fmt.Fprintf(os.Stderr, "%q: %v\n", provider, err)
			failures++
			if first == nil {
				first = err
			}
		}
	}
	if first != nil {
		return fail(status(first), "Authentication check failed for %d of %d site(s).", failures, len(providers))
	}
	return nil
}
