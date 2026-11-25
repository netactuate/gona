package gona

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

type testRoundTripper struct {
	handler http.HandlerFunc
}

func (rt testRoundTripper) RoundTrip(req *http.Request) (*http.Response, error) {
	rec := httptest.NewRecorder()
	rt.handler(rec, req)
	return rec.Result(), nil
}

func newTestClient(t *testing.T, handler http.HandlerFunc) *Client {
	t.Helper()
	c := NewClientCustom("test-key", "https://example.invalid/")
	c.client.Transport = testRoundTripper{handler: handler}
	return c
}

func TestDeleteBGPSessionAlreadyGoneIsNotFound(t *testing.T) {
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnprocessableEntity)
		w.Write([]byte(`{"result":"error","message":"validation_failed","code":422,"fields":{"session_id":["The bgp session id could not be found"]}}`))
	})

	if err := c.DeleteBGPSession(999); !IsNotFound(err) {
		t.Fatalf("want a not-found error, got: %v", err)
	}
}

// A genuine validation error on the same endpoint must still surface --
// the special case only matches the specific "already gone" message.
func TestDeleteBGPSessionReturnsRealErrors(t *testing.T) {
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnprocessableEntity)
		w.Write([]byte(`{"result":"error","message":"validation failed","code":422,"fields":{"id":["some other real problem"]}}`))
	})

	if err := c.DeleteBGPSession(999); err == nil {
		t.Fatal("expected a genuine validation error to propagate")
	}
}

func TestDeleteBGPSessionSucceedsOnOK(t *testing.T) {
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"result":"success","code":200}`))
	})

	if err := c.DeleteBGPSession(999); err != nil {
		t.Fatalf("expected a normal delete to succeed, got: %v", err)
	}
}

func TestGetBGPSessionsSkipsSessionGoneBetweenListAndGet(t *testing.T) {
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/bgp/bgpsessions":
			w.Write([]byte(`{"result":"success","code":200,"data":[{"id":1,"customer_peer_ip":"192.0.2.10"},{"id":2,"customer_peer_ip":"192.0.2.10"}]}`))
		case "/cloud/networkips/7":
			w.Write([]byte(`{"result":"success","code":200,"data":{"IPv4":[{"ip":"192.0.2.10"}],"IPv6":[]}}`))
		case "/bgp/bgpsession/1":
			w.WriteHeader(http.StatusUnprocessableEntity)
			w.Write([]byte(`{"result":"error","message":"validation_failed","code":422,"fields":{"id":["The bgp id could not be found"]}}`))
		case "/bgp/bgpsession/2":
			w.Write([]byte(`{"result":"success","code":200,"data":{"id":2,"customer_peer_ip":"192.0.2.10","provider_ip_type":"ipv4"}}`))
		default:
			t.Fatalf("unexpected %s", r.URL.Path)
		}
	})
	sessions, err := c.GetBGPSessions(7)
	if err != nil || len(sessions) != 1 || sessions[0].ID != 2 {
		t.Fatalf("want only session 2, got %+v, %v", sessions, err)
	}
}
