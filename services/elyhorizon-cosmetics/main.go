package main

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha1"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"math/big"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"
)

const (
	maxBody      = 1 << 20
	maxAccounts  = 10_000
	challengeTTL = 2 * time.Minute
	sessionTTL   = time.Hour
)

var (
	plain    = regexp.MustCompile(`^[a-zA-Z0-9_]{1,64}$`)
	username = regexp.MustCompile(`^[a-zA-Z0-9_]{1,16}$`)
	uuid     = regexp.MustCompile(`^[a-f0-9]{32}$`)
)

type item struct {
	ID   string `json:"id"`
	Hash string `json:"hash"`
}

type profile struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type session struct {
	profile
	until time.Time
}

type outfit struct {
	Items  map[string]string `json:"items,omitempty"`
	Item   string            `json:"item,omitempty"`
	Hidden bool              `json:"hidden,omitempty"`
}

type worn struct {
	TTL     int               `json:"ttl"`
	Players map[string][]item `json:"players"`
	Horizon []string          `json:"horizon"`
}

type service struct {
	client                   *http.Client
	upstream, ely, stateFile string
	trial                    item
	slot                     string
	items                    map[string]item
	slots                    map[string]string
	owned                    []string
	mu                       sync.Mutex
	challenges               map[string]time.Time
	sessions                 map[string]session
	outfits                  map[string]outfit
}

func validSlot(slot string) bool {
	switch slot {
	case "head", "back", "torso", "shoulder", "companion", "trail", "aura", "name_tag", "emote":
		return true
	default:
		return false
	}
}

func main() {
	listen := flag.String("listen", "127.0.0.1:8090", "HTTP address behind an HTTPS reverse proxy")
	state := flag.String("state", "outfits.json", "path to the outfit state file")
	trial := flag.String("trial-item", "", "public Horizon catalogue item to grant on this service")
	flag.Parse()
	if !plain.MatchString(*trial) {
		log.Fatal("set -trial-item to a catalogue item ID")
	}
	s := &service{
		client:     &http.Client{Timeout: 8 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }},
		upstream:   "https://cosmetics2.playhorizon.dev",
		ely:        "https://authserver.ely.by",
		stateFile:  *state,
		challenges: make(map[string]time.Time),
		sessions:   make(map[string]session),
		outfits:    make(map[string]outfit),
	}
	if err := s.load(*trial); err != nil {
		log.Fatal(err)
	}
	server := &http.Server{Addr: *listen, Handler: s.routes(), ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout: 10 * time.Second, WriteTimeout: 15 * time.Second, IdleTimeout: 30 * time.Second, MaxHeaderBytes: 16 << 10}
	listener, err := net.Listen("tcp", *listen)
	if err != nil {
		log.Fatal(err)
	}
	log.Printf("listening on %s", listener.Addr())
	log.Fatal(server.Serve(listener))
}

func (s *service) load(trial string) error {
	if f, err := os.Open(s.stateFile); err == nil {
		defer f.Close()
		dec := json.NewDecoder(io.LimitReader(f, 2*maxBody))
		if err := dec.Decode(&s.outfits); err != nil || dec.Decode(new(any)) != io.EOF || s.outfits == nil || len(s.outfits) > maxAccounts {
			return errors.New("invalid outfit state file")
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}
	var catalogue struct {
		Items []struct {
			item
			Slot string `json:"slot"`
		} `json:"items"`
	}
	s.items = make(map[string]item)
	s.slots = make(map[string]string)
	if err := s.fetch(context.Background(), http.MethodGet, s.upstream+"/v1/catalogue", nil, &catalogue); err != nil {
		return err
	}
	for _, entry := range catalogue.Items {
		if !plain.MatchString(entry.ID) || !plain.MatchString(entry.Hash) {
			continue
		}
		s.items[entry.ID] = entry.item
		s.slots[entry.ID] = entry.Slot
		s.owned = append(s.owned, entry.ID)
		if entry.ID == trial && plain.MatchString(entry.Hash) {
			switch entry.Slot {
			case "head", "back", "torso", "shoulder", "companion", "trail", "aura", "name_tag", "emote":
				s.trial, s.slot = entry.item, entry.Slot
			}
		}
	}
	if s.trial.ID != "" {
		for id, saved := range s.outfits {
			if saved.Item == "" {
				continue
			}
			if saved.Items == nil {
				saved.Items = make(map[string]string)
			}
			if saved.Items[s.slot] == "" && saved.Item == s.trial.ID {
				saved.Items[s.slot] = saved.Item
			}
			saved.Item = ""
			s.outfits[id] = saved
		}
		return nil
	}
	return fmt.Errorf("trial item %q is missing or cannot be equipped", trial)
}

func (s *service) routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusNoContent) })
	mux.HandleFunc("GET /v1/catalogue", s.public)
	mux.HandleFunc("GET /v1/shop", s.public)
	mux.HandleFunc("GET /v1/items/{id}", s.public)
	mux.HandleFunc("POST /v1/auth/start", s.start)
	mux.HandleFunc("POST /v1/auth/finish", s.finish)
	mux.HandleFunc("GET /v1/me", s.account)
	mux.HandleFunc("PUT /v1/equipped", s.account)
	mux.HandleFunc("PUT /v1/visible", s.account)
	mux.HandleFunc("POST /v1/worn", s.getWorn)
	connections := make(chan struct{}, 24)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case connections <- struct{}{}:
			defer func() { <-connections }()
			mux.ServeHTTP(w, r)
		default:
			fail(w, http.StatusServiceUnavailable, "try_again")
		}
	})
}

func reply(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}

func fail(w http.ResponseWriter, status int, code string) {
	reply(w, status, map[string]string{"error": code})
}

func read(w http.ResponseWriter, r *http.Request, target any) bool {
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096))
	if dec.Decode(target) != nil || dec.Decode(new(any)) != io.EOF {
		fail(w, http.StatusBadRequest, "invalid_json")
		return false
	}
	return true
}

func (s *service) request(ctx context.Context, method, endpoint string, data []byte) (int, []byte, error) {
	r, err := http.NewRequestWithContext(ctx, method, endpoint, bytes.NewReader(data))
	if err != nil {
		return 0, nil, err
	}
	if data != nil {
		r.Header.Set("Content-Type", "application/json")
	}
	res, err := s.client.Do(r)
	if err != nil {
		return 0, nil, err
	}
	defer res.Body.Close()
	b, err := io.ReadAll(io.LimitReader(res.Body, maxBody+1))
	if len(b) > maxBody {
		return 0, nil, errors.New("upstream response too large")
	}
	return res.StatusCode, b, err
}

func (s *service) fetch(ctx context.Context, method, endpoint string, data []byte, target any) error {
	status, b, err := s.request(ctx, method, endpoint, data)
	if err != nil {
		return err
	}
	if status != http.StatusOK {
		return fmt.Errorf("upstream HTTP %d", status)
	}
	return json.Unmarshal(b, target)
}

func (s *service) public(w http.ResponseWriter, r *http.Request) {
	path := r.URL.Path
	if id := r.PathValue("id"); id != "" {
		hash := r.URL.Query().Get("hash")
		if !plain.MatchString(id) || !plain.MatchString(hash) {
			fail(w, http.StatusBadRequest, "invalid_item")
			return
		}
		path = "/v1/items/" + id + "?hash=" + hash
	}
	status, data, err := s.request(r.Context(), http.MethodGet, s.upstream+path, nil)
	if err != nil || (status != http.StatusOK && status != http.StatusNotFound) || !json.Valid(data) {
		fail(w, http.StatusBadGateway, "horizon_unavailable")
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "public, max-age=60")
	w.WriteHeader(status)
	_, _ = w.Write(data)
}

func (s *service) start(w http.ResponseWriter, r *http.Request) {
	if !read(w, r, &struct{}{}) {
		return
	}
	// Horizon auth v2 takes a 20-byte nonce encoded as lowercase hex.
	var raw [20]byte
	_, _ = rand.Read(raw[:])
	nonce := hex.EncodeToString(raw[:])
	now := time.Now()
	s.mu.Lock()
	defer s.mu.Unlock()
	for key, until := range s.challenges {
		if !now.Before(until) {
			delete(s.challenges, key)
		}
	}
	if len(s.challenges) >= 1024 {
		fail(w, http.StatusTooManyRequests, "try_again")
		return
	}
	s.challenges[nonce] = now.Add(challengeTTL)
	reply(w, http.StatusOK, map[string]any{"nonce": nonce, "v": 2, "expires_in": int(challengeTTL.Seconds())})
}

func serverID(raw []byte) string {
	digest := sha1.Sum(append([]byte("horizon-cosmetics-auth/v2\x00"), raw...))
	value := new(big.Int).SetBytes(digest[:])
	if digest[0]&0x80 != 0 {
		value.Sub(value, new(big.Int).Lsh(big.NewInt(1), 160))
	}
	return value.Text(16)
}

func (s *service) finish(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Nonce   string `json:"nonce"`
		Name    string `json:"name"`
		Version int    `json:"v"`
	}
	if !read(w, r, &in) {
		return
	}
	raw, err := hex.DecodeString(in.Nonce)
	if err != nil || len(raw) != 20 || in.Version != 2 || !username.MatchString(in.Name) {
		fail(w, http.StatusBadRequest, "invalid_challenge")
		return
	}
	s.mu.Lock()
	until := s.challenges[in.Nonce]
	delete(s.challenges, in.Nonce)
	s.mu.Unlock()
	if !time.Now().Before(until) {
		fail(w, http.StatusUnauthorized, "expired_challenge")
		return
	}
	query := url.Values{"username": {in.Name}, "serverId": {serverID(raw)}}
	status, data, err := s.request(r.Context(), http.MethodGet, s.ely+"/session/hasJoined?"+query.Encode(), nil)
	if err != nil || status == 429 || status >= 500 {
		fail(w, http.StatusBadGateway, "ely_unavailable")
		return
	}
	var player profile
	if status != http.StatusOK || json.Unmarshal(data, &player) != nil || !uuid.MatchString(player.ID) || !strings.EqualFold(player.Name, in.Name) {
		fail(w, http.StatusUnauthorized, "not_joined")
		return
	}
	token, now := rand.Text(), time.Now()
	s.mu.Lock()
	defer s.mu.Unlock()
	for key, session := range s.sessions {
		if !now.Before(session.until) {
			delete(s.sessions, key)
		}
	}
	if len(s.sessions) >= maxAccounts {
		fail(w, http.StatusTooManyRequests, "try_again")
		return
	}
	s.sessions[token] = session{player, now.Add(sessionTTL)}
	reply(w, http.StatusOK, map[string]any{"session": token, "uuid": player.ID, "name": player.Name, "expires_in": int(sessionTTL.Seconds())})
}

func (s *service) account(w http.ResponseWriter, r *http.Request) {
	token, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	s.mu.Lock()
	player := s.sessions[token]
	s.mu.Unlock()
	if !ok || !time.Now().Before(player.until) {
		fail(w, http.StatusUnauthorized, "no_session")
		return
	}
	var equip struct {
		Slot string          `json:"slot"`
		Item json.RawMessage `json:"item"`
	}
	var visibility struct {
		Visible *bool `json:"visible"`
	}
	var nextItem string
	switch r.Pattern {
	case "PUT /v1/equipped":
		if !read(w, r, &equip) {
			return
		}
		if json.Unmarshal(equip.Item, &nextItem) != nil {
			fail(w, http.StatusBadRequest, "invalid_item")
			return
		}
		if string(equip.Item) != "null" && s.slots[nextItem] != equip.Slot {
			fail(w, http.StatusForbidden, "not_owned")
			return
		}
		if !validSlot(equip.Slot) {
			fail(w, http.StatusBadRequest, "wrong_slot")
			return
		}
		if string(equip.Item) != "null" && s.items[nextItem].ID == "" {
			fail(w, http.StatusForbidden, "not_owned")
			return
		}
	case "PUT /v1/visible":
		if !read(w, r, &visibility) {
			return
		}
		if visibility.Visible == nil {
			fail(w, http.StatusBadRequest, "invalid_visibility")
			return
		}
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	next := s.outfits[player.ID]
	if r.Method == http.MethodPut {
		if visibility.Visible != nil {
			next.Hidden = !*visibility.Visible
		} else {
			if next.Items == nil {
				next.Items = make(map[string]string)
			}
			if string(equip.Item) == "null" {
				delete(next.Items, equip.Slot)
			} else {
				next.Items[equip.Slot] = nextItem
			}
		}
		if err := s.save(player.ID, next); err != nil {
			log.Printf("save outfits: %v", err)
			fail(w, http.StatusServiceUnavailable, "save_failed")
			return
		}
	}
	equipped := make(map[string]string, len(next.Items)+1)
	for slot, id := range next.Items {
		if s.slots[id] == slot {
			equipped[slot] = id
		}
	}
	if next.Item == s.trial.ID {
		equipped[s.slot] = next.Item
	}
	reply(w, http.StatusOK, map[string]any{"uuid": player.ID, "name": player.Name, "owned": s.owned,
		"equipped": equipped, "visible": !next.Hidden, "claim": map[string]any{"state": "closed", "items": []string{}}})
}

func (s *service) save(id string, value outfit) error {
	old, existed := s.outfits[id]
	if !existed && len(s.outfits) >= maxAccounts {
		return errors.New("outfit limit reached")
	}
	s.outfits[id] = value
	err := s.persist()
	if err != nil {
		if existed {
			s.outfits[id] = old
		} else {
			delete(s.outfits, id)
		}
	}
	return err
}

// ponytail: one writer and small state. Use a database if writes or account count grow.
func (s *service) persist() error {
	f, err := os.CreateTemp(filepath.Dir(s.stateFile), ".outfits-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	err = json.NewEncoder(f).Encode(s.outfits)
	if err == nil {
		err = f.Sync()
	}
	closeErr := f.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Rename(f.Name(), s.stateFile)
}

func (s *service) getWorn(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Players []string `json:"players"`
	}
	if !read(w, r, &in) {
		return
	}
	if len(in.Players) > 64 {
		fail(w, http.StatusBadRequest, "too_many_players")
		return
	}
	for _, id := range in.Players {
		if !uuid.MatchString(id) {
			fail(w, http.StatusBadRequest, "invalid_uuid")
			return
		}
	}
	answer := worn{TTL: 60, Players: map[string][]item{}, Horizon: []string{}}
	var upstream worn
	if len(in.Players) > 0 {
		body, _ := json.Marshal(in)
		if s.fetch(r.Context(), http.MethodPost, s.upstream+"/v1/worn", body, &upstream) == nil {
			if upstream.Players != nil {
				answer.Players = upstream.Players
			}
			if upstream.Horizon != nil {
				answer.Horizon = upstream.Horizon
			}
		}
	}
	s.mu.Lock()
	for _, id := range in.Players {
		if outfit, ok := s.outfits[id]; ok {
			if outfit.Hidden {
				delete(answer.Players, id)
			} else {
				wornItems := make([]item, 0, len(outfit.Items)+1)
				for slot, itemID := range outfit.Items {
					if slot != "emote" && s.slots[itemID] == slot {
						wornItems = append(wornItems, s.items[itemID])
					}
				}
				if outfit.Item == s.trial.ID {
					wornItems = append(wornItems, s.trial)
				}
				if len(wornItems) > 0 {
					answer.Players[id] = wornItems
				} else {
					delete(answer.Players, id)
				}
			}
		}
	}
	s.mu.Unlock()
	reply(w, http.StatusOK, answer)
}
