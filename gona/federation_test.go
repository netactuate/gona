package gona

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"testing"
	"time"
)

// fakeFederationAPI issues tok-1, tok-2, ... with the given lifetime and records other requests.
type fakeFederationAPI struct {
	mu        sync.Mutex
	expiresIn int
	exchanges int
	subjects  []string
	requests  []*http.Request
	bodies    []string
	refuse    map[string]string // key -> message answered with 403
}

func (f *fakeFederationAPI) handler(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()
	body, _ := io.ReadAll(r.Body)
	if strings.HasSuffix(r.URL.Path, "/iam/federation/token") {
		form, _ := parseForm(string(body))
		f.exchanges++
		f.subjects = append(f.subjects, form["subject_token"])
		json.NewEncoder(w).Encode(map[string]interface{}{
			"result": "success", "code": 200,
			"data": map[string]interface{}{"access_token": "ntk-tok-" + string(rune('0'+f.exchanges)), "expires_in": f.expiresIn},
		})
		return
	}
	f.requests = append(f.requests, r)
	f.bodies = append(f.bodies, string(body))
	key := r.Header.Get("X-API-Key")
	if key == "" {
		key = r.URL.Query().Get("key")
	}
	if msg, ok := f.refuse[key]; ok {
		w.WriteHeader(http.StatusForbidden)
		w.Write([]byte(`{"result":"error","message":"` + msg + `","code":403}`))
		return
	}
	w.Write([]byte(`{"result":"success","code":200,"data":{"ok":true}}`))
}

func parseForm(s string) (map[string]string, error) {
	out := map[string]string{}
	for _, kv := range strings.Split(s, "&") {
		parts := strings.SplitN(kv, "=", 2)
		if len(parts) == 2 {
			out[parts[0]] = parts[1]
		}
	}
	return out, nil
}

func newFederationTest(t *testing.T, expiresIn int) (*fakeFederationAPI, *Client, *FederationKeySource, *time.Time) {
	t.Helper()
	f := &fakeFederationAPI{expiresIn: expiresIn, refuse: map[string]string{}}
	srv := httptest.NewServer(http.HandlerFunc(f.handler))
	t.Cleanup(srv.Close)
	c := NewClientCustom("", srv.URL+"/api/")
	n := 0
	ks := NewFederationKeySource(c, func(ctx context.Context) (string, string, error) {
		n++
		return "google-token-" + string(rune('0'+n)), FederationSubjectTokenTypeIDToken, nil
	})
	clock := time.Date(2026, 11, 19, 12, 0, 0, 0, time.UTC)
	ks.now = func() time.Time { return clock }
	c.SetKeySource(ks)
	c.SetKeyInHeader(true)
	return f, c, ks, &clock
}

// Without a key source or the header option, the key goes in the query string.
func TestKeyInQueryUnchanged(t *testing.T) {
	var got *http.Request
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got = r
		w.Write([]byte(`{"result":"success","code":200,"data":[]}`))
	}))
	t.Cleanup(srv.Close)

	c := NewClientCustom("legacy-key", srv.URL+"/api/")
	if err := c.get(context.Background(), "account/ssh_keys", &[]SSHKey{}); err != nil {
		t.Fatal(err)
	}
	if got.URL.RequestURI() != "/api/account/ssh_keys?key=legacy-key" || got.Header.Get("X-API-Key") != "" {
		t.Fatalf("v2 request: %s header=%q", got.URL.RequestURI(), got.Header.Get("X-API-Key"))
	}

	v3 := NewV3Client("legacy-key", srv.URL)
	if _, err := v3.get("/vpcs/1"); err != nil {
		t.Fatal(err)
	}
	if got.URL.RequestURI() != "/vpcs/1?key=legacy-key" || got.Header.Get("X-API-Key") != "" {
		t.Fatalf("v3 request: %s header=%q", got.URL.RequestURI(), got.Header.Get("X-API-Key"))
	}
}

// With the header option the key goes in X-API-Key and not in the URL.
func TestKeyInHeader(t *testing.T) {
	var got *http.Request
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got = r
		w.Write([]byte(`{"result":"success","code":200,"data":[]}`))
	}))
	t.Cleanup(srv.Close)

	c := NewClientCustom("legacy-key", srv.URL+"/api/")
	c.SetKeyInHeader(true)
	if err := c.get(context.Background(), "account/ssh_keys?x=1", &[]SSHKey{}); err != nil {
		t.Fatal(err)
	}
	if got.URL.RequestURI() != "/api/account/ssh_keys?x=1" || got.Header.Get("X-API-Key") != "legacy-key" {
		t.Fatalf("v2 request: %s header=%q", got.URL.RequestURI(), got.Header.Get("X-API-Key"))
	}

	v3 := NewV3Client("legacy-key", srv.URL)
	v3.SetKeyInHeader(true)
	if _, err := v3.get("/vpcs/1"); err != nil {
		t.Fatal(err)
	}
	if got.URL.RequestURI() != "/vpcs/1" || got.Header.Get("X-API-Key") != "legacy-key" {
		t.Fatalf("v3 request: %s header=%q", got.URL.RequestURI(), got.Header.Get("X-API-Key"))
	}
}

// A token is reused until it is close to expiry.
func TestFederationKeySourceRefreshesBeforeExpiry(t *testing.T) {
	f, c, _, clock := newFederationTest(t, 60)

	for i := 0; i < 3; i++ {
		if err := c.get(context.Background(), "x", nil); err != nil {
			t.Fatal(err)
		}
	}
	if f.exchanges != 1 || f.requests[2].Header.Get("X-API-Key") != "ntk-tok-1" {
		t.Fatalf("exchanges=%d key=%q", f.exchanges, f.requests[2].Header.Get("X-API-Key"))
	}

	*clock = clock.Add(47 * time.Second)
	c.get(context.Background(), "x", nil)
	if f.exchanges != 1 {
		t.Fatalf("refreshed too early: %d exchanges", f.exchanges)
	}
	*clock = clock.Add(2 * time.Second)
	c.get(context.Background(), "x", nil)
	if f.exchanges != 2 || f.requests[4].Header.Get("X-API-Key") != "ntk-tok-2" {
		t.Fatalf("exchanges=%d key=%q", f.exchanges, f.requests[4].Header.Get("X-API-Key"))
	}
	if f.subjects[1] != "google-token-2" {
		t.Fatalf("subject token not fetched again: %v", f.subjects)
	}
}

// A long-lived token is refreshed at most 5 minutes before it expires.
func TestFederationKeySourceMarginCap(t *testing.T) {
	f, c, _, clock := newFederationTest(t, 3600)
	c.get(context.Background(), "x", nil)
	*clock = clock.Add(54*time.Minute + 59*time.Second)
	c.get(context.Background(), "x", nil)
	if f.exchanges != 1 {
		t.Fatalf("refreshed too early: %d exchanges", f.exchanges)
	}
	*clock = clock.Add(2 * time.Second)
	c.get(context.Background(), "x", nil)
	if f.exchanges != 2 {
		t.Fatalf("not refreshed: %d exchanges", f.exchanges)
	}
}

// A refused token is exchanged again and the call is retried once.
func TestFederationKeySourceRetriesRefusedKey(t *testing.T) {
	f, c, ks, _ := newFederationTest(t, 3600)
	f.refuse["ntk-tok-1"] = "Key is invalid"

	if err := c.postJSON(context.Background(), "thing", []byte(`{"a":1}`), nil); err != nil {
		t.Fatalf("v2: %v", err)
	}
	if f.exchanges != 2 || len(f.requests) != 2 || f.bodies[1] != `{"a":1}` || f.requests[1].Header.Get("X-API-Key") != "ntk-tok-2" {
		t.Fatalf("v2 retry: exchanges=%d requests=%d bodies=%q", f.exchanges, len(f.requests), f.bodies)
	}

	f.refuse["ntk-tok-2"] = "Key is invalid"
	srv := httptest.NewServer(http.HandlerFunc(f.handler))
	t.Cleanup(srv.Close)
	v3 := NewV3Client("", srv.URL)
	v3.SetKeySource(ks)
	v3.SetKeyInHeader(true)
	if _, err := v3.doRequest("POST", "/vpcs", map[string]int{"b": 2}); err != nil {
		t.Fatalf("v3: %v", err)
	}
	last := len(f.bodies) - 1
	if f.exchanges != 3 || f.bodies[last] != `{"b":2}` || f.requests[last].Header.Get("X-API-Key") != "ntk-tok-3" {
		t.Fatalf("v3 retry: exchanges=%d bodies=%q", f.exchanges, f.bodies)
	}
}

// A refusal for the caller's address is not retried.
func TestFederationKeySourceNoRetryOnIPRefusal(t *testing.T) {
	f, c, _, _ := newFederationTest(t, 3600)
	f.refuse["ntk-tok-1"] = "Access Denied for IP: 192.0.2.1"
	if err := c.get(context.Background(), "x", nil); err == nil {
		t.Fatal("want the refusal")
	}
	if f.exchanges != 1 || len(f.requests) != 1 {
		t.Fatalf("retried: exchanges=%d requests=%d", f.exchanges, len(f.requests))
	}
}

// Tokens are not logged or included in errors.
func TestExchangeFederationTokenNeverLogsTokens(t *testing.T) {
	var logs bytes.Buffer
	log.SetOutput(&logs)
	t.Cleanup(func() { log.SetOutput(os.Stderr) })
	t.Setenv("NA_API_DEBUG", "1")

	f, c, _, _ := newFederationTest(t, 3600)
	if err := c.get(context.Background(), "x", nil); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(logs.String(), "google-token") || strings.Contains(logs.String(), "ntk-tok") {
		t.Fatalf("token in debug log:\n%s", logs.String())
	}
	if f.exchanges != 1 {
		t.Fatal("no exchange")
	}

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusForbidden)
		w.Write([]byte(`{"result":"error","message":"Subject token is invalid","code":403}`))
	}))
	t.Cleanup(srv.Close)
	_, err := NewClientCustom("", srv.URL+"/api/").ExchangeFederationToken(context.Background(), "google-secret", FederationSubjectTokenTypeIDToken)
	if err == nil || err.Error() != "federation token exchange refused: HTTP 403: Subject token is invalid" {
		t.Fatalf("error: %v", err)
	}
	if strings.Contains(logs.String(), "google-secret") {
		t.Fatalf("token in debug log:\n%s", logs.String())
	}
}

// Later pages of a list use the replacement key.
func TestRefusedKeyRetryThenPagination(t *testing.T) {
	f, c, _, _ := newFederationTest(t, 3600)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/iam/federation/token") {
			f.handler(w, r)
			return
		}
		key := r.Header.Get("X-API-Key")
		if key == "ntk-tok-1" {
			w.WriteHeader(http.StatusForbidden)
			w.Write([]byte(`{"result":"error","message":"Key is invalid","code":403}`))
			return
		}
		if key != "ntk-tok-2" {
			t.Errorf("page %s sent key %q", r.URL.Query().Get("page"), key)
		}
		page := r.URL.Query().Get("page")
		if page == "" {
			page = "1"
		}
		w.Write([]byte(`{"result":"success","code":200,"data":{"paginator":{"current_page":` + page + `,"last_page":2,"data":[{"id":` + page + `}]}}}`))
	}))
	t.Cleanup(srv.Close)
	paged := NewClientCustom("", srv.URL+"/api/")
	paged.SetKeySource(c.keySource)
	paged.SetKeyInHeader(true)

	var rows []struct{ ID int }
	if err := paged.get(context.Background(), "things", &rows); err != nil {
		t.Fatal(err)
	}
	if len(rows) != 2 || rows[1].ID != 2 {
		t.Fatalf("rows: %+v", rows)
	}
}

// Requests refused together share one new exchange.
func TestConcurrentRefusalsExchangeOnce(t *testing.T) {
	f, c, _, _ := newFederationTest(t, 3600)
	f.refuse["ntk-tok-1"] = "Key is invalid"
	if _, err := c.keySource.Key(context.Background(), ""); err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if err := c.get(context.Background(), "x", nil); err != nil {
				t.Error(err)
			}
		}()
	}
	wg.Wait()
	if f.exchanges != 2 {
		t.Fatalf("exchanges: %d", f.exchanges)
	}
}

// A retry replaces only the key in the query string.
func TestRefusedKeyRetryInQuery(t *testing.T) {
	f, c, _, _ := newFederationTest(t, 3600)
	c.SetKeyInHeader(false)
	f.refuse["ntk-tok-1"] = "Key is invalid"
	if err := c.get(context.Background(), "x?b=2&a=1", nil); err != nil {
		t.Fatal(err)
	}
	if got := f.requests[1].URL.RawQuery; got != "b=2&a=1&key=ntk-tok-2" {
		t.Fatalf("retry query: %s", got)
	}
}

// A token without a lifetime is an error.
func TestExchangeRejectsZeroLifetime(t *testing.T) {
	_, c, _, _ := newFederationTest(t, 0)
	if err := c.get(context.Background(), "x", nil); err == nil || !strings.Contains(err.Error(), "unexpected response") {
		t.Fatalf("got %v", err)
	}
}
