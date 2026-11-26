package main

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
)

type cityTransport func(*http.Request) (*http.Response, error)

func (f cityTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestCityLoginAndRecordRequest(t *testing.T) {
	var device string
	var calls []string
	c := cityClient{
		base: "https://city.example",
		http: &http.Client{Transport: cityTransport(func(r *http.Request) (*http.Response, error) {
			var cookie struct {
				Device string `json:"deviceid"`
				SID    string `json:"sid"`
				UID    int64  `json:"uid"`
			}
			if err := json.Unmarshal([]byte(r.Header.Get("Cookies")), &cookie); err != nil || len(cookie.Device) != 40 {
				t.Fatalf("invalid login header: %v", err)
			}
			calls = append(calls, r.URL.Path)
			var response string
			switch r.URL.Path {
			case "/users/initSession":
				device = cookie.Device
				response = `{"code":0,"data":"test-session"}`
			case "/users/emailLogin":
				var body map[string]string
				err := json.NewDecoder(r.Body).Decode(&body)
				if err != nil || body["email"] != "test@example.invalid" || body["passwd"] != "test-password" ||
					cookie.Device != device || cookie.SID != "test-session" {
					t.Fatal("invalid email login request")
				}
				response = `{"code":0,"data":{"user":{"id":321}}}`
			case "/record/getRoomData":
				var body struct {
					ID string `json:"keyValue"`
				}
				if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.ID != "TEST1234567890123456" ||
					cookie.Device != device || cookie.SID != "test-session" || cookie.UID != 321 {
					t.Fatal("invalid record request")
				}
				response = `{"code":0,"data":{"handRecord":[]}}`
			default:
				t.Fatalf("unexpected route %s", r.URL.Path)
			}
			return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(response))}, nil
		})},
	}
	creds := cityCredentials{Email: "test@example.invalid", Password: "test-password", Version: "test-version"}
	session, err := c.login(creds, "identity")
	if err != nil || session.UID != 321 || session.CredentialID != "identity" {
		t.Fatalf("login failed: %v", err)
	}
	var record json.RawMessage
	err = c.request("/record/getRoomData", creds.Version, session, map[string]any{
		"keyValue": "TEST1234567890123456", "isObserve": false,
	}, &record)
	if err != nil || len(calls) != 3 || string(record) != `{"handRecord":[]}` {
		t.Fatalf("unexpected fetch result: %v", err)
	}
}

func TestCityTileNotation(t *testing.T) {
	for code, want := range map[int]string{0x01: "1p", 0x11: "1s", 0x21: "1m", 0x71: "P", 0x91: "C", 0x105: "5pr", 0x115: "5sr", 0x125: "5mr"} {
		if got, err := cityTile(code); err != nil || got != want {
			t.Errorf("tile %#x = %q, %v; wanted %q", code, got, err, want)
		}
	}
}
