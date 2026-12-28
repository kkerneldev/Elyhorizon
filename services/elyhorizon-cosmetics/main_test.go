package main

import (
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestElyOutfit(t *testing.T) {
	const player = "11111111111141118111111111111111"
	const other = "22222222222242228222222222222222"
	const nonce = "000102030405060708090a0b0c0d0e0f10111213"
	const server = "3a2531b13b97a069ba697f0ef0c618e5a6c66ec6"
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "" {
			t.Error("service leaked its authorization header")
		}
		switch r.URL.Path {
		case "/session/hasJoined":
			if r.URL.Query().Get("serverId") != server || r.URL.Query().Get("username") != "Player" {
				w.WriteHeader(http.StatusNoContent)
				return
			}
			fmt.Fprintf(w, `{"id":%q,"name":"Player"}`, player)
		case "/v1/catalogue":
			fmt.Fprint(w, `{"items":[{"id":"trial_hat","hash":"a1","slot":"head"},{"id":"trial_cape","hash":"c3","slot":"back"},{"id":"trial_emote","hash":"e4","slot":"emote"}]}`)
		case "/v1/worn":
			fmt.Fprintf(w, `{"ttl":300,"players":{%q:[{"id":"other_hat","hash":"b2"}]},"horizon":[%q]}`, other, other)
		default:
			http.NotFound(w, r)
		}
	}))
	defer upstream.Close()
	state := filepath.Join(t.TempDir(), "outfits.json")
	open := func() *service {
		s := &service{client: upstream.Client(), upstream: upstream.URL, ely: upstream.URL, stateFile: state,
			outfits: map[string]outfit{}, challenges: map[string]time.Time{}, sessions: map[string]session{}}
		if err := s.load("trial_hat"); err != nil {
			t.Fatal(err)
		}
		return s
	}
	s := open()
	call := func(s *service, method, path, body, token string, want int) *httptest.ResponseRecorder {
		t.Helper()
		r := httptest.NewRequest(method, path, strings.NewReader(body))
		if token != "" {
			r.Header.Set("Authorization", "Bearer "+token)
		}
		w := httptest.NewRecorder()
		s.routes().ServeHTTP(w, r)
		if w.Code != want {
			t.Fatalf("%s %s: got %d, want %d: %s", method, path, w.Code, want, w.Body)
		}
		return w
	}
	started := call(s, "POST", "/v1/auth/start", "{}", "", 200)
	var challenge struct {
		Nonce string
		V     int
	}
	if err := json.Unmarshal(started.Body.Bytes(), &challenge); err != nil {
		t.Fatal(err)
	}
	if raw, err := hex.DecodeString(challenge.Nonce); err != nil || len(raw) != 20 || challenge.V != 2 {
		t.Fatalf("invalid challenge: %s", started.Body)
	}
	s.challenges[nonce] = time.Now().Add(time.Minute)
	finish := fmt.Sprintf(`{"nonce":%q,"name":"Player","v":2}`, nonce)
	equip := `{"slot":"head","item":"trial_hat"}`
	call(s, "PUT", "/v1/equipped", equip, "", 401)
	auth := call(s, "POST", "/v1/auth/finish", finish, "", 200)
	var signed struct{ Session, UUID string }
	if err := json.Unmarshal(auth.Body.Bytes(), &signed); err != nil {
		t.Fatal(err)
	}
	if signed.UUID != player || signed.Session == "" {
		t.Fatalf("invalid login: %s", auth.Body)
	}
	me := call(s, "GET", "/v1/me", "", signed.Session, 200)
	var account struct {
		Owned []string `json:"owned"`
	}
	if err := json.Unmarshal(me.Body.Bytes(), &account); err != nil || len(account.Owned) != 3 {
		t.Fatalf("catalogue items not granted: %s", me.Body)
	}
	call(s, "POST", "/v1/auth/finish", finish, "", 401)
	call(s, "PUT", "/v1/equipped", `{"slot":"head","item":"other_hat"}`, signed.Session, 403)
	call(s, "PUT", "/v1/equipped", equip, signed.Session, 200)
	call(s, "PUT", "/v1/equipped", `{"slot":"back","item":"trial_cape"}`, signed.Session, 200)
	call(s, "PUT", "/v1/equipped", `{"slot":"emote","item":"trial_emote"}`, signed.Session, 200)
	players := fmt.Sprintf(`{"players":[%q,%q]}`, player, other)
	check := func(s *service, visible bool) {
		t.Helper()
		response := call(s, "POST", "/v1/worn", players, "", 200)
		var answer worn
		if err := json.Unmarshal(response.Body.Bytes(), &answer); err != nil {
			t.Fatal(err)
		}
		local, exists := answer.Players[player]
		remote := answer.Players[other]
		found := map[string]string{}
		for _, item := range local {
			found[item.ID] = item.Hash
		}
		if exists != visible || (visible && (len(local) != 2 || found["trial_hat"] != "a1" || found["trial_cape"] != "c3" || found["trial_emote"] != "")) ||
			len(remote) != 1 || remote[0].ID != "other_hat" || len(answer.Horizon) != 1 || answer.Horizon[0] != other {
			t.Fatalf("unexpected public outfit: %s", response.Body)
		}
	}
	check(open(), true)
	call(s, "PUT", "/v1/visible", `{"visible":false}`, signed.Session, 200)
	check(open(), false)
}
