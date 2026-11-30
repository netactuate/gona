package gona

import (
	"net/http"
	"strings"
	"testing"
	"time"
)

func fastDeleteRetries(t *testing.T) {
	t.Helper()
	old := V3DeleteRetryDelays
	V3DeleteRetryDelays = []time.Duration{time.Millisecond, time.Millisecond, time.Millisecond}
	t.Cleanup(func() { V3DeleteRetryDelays = old })
}

func TestV3DeleteRetriesTransientFailures(t *testing.T) {
	for name, first := range map[string]struct {
		status int
		body   string
	}{
		"busy": {400, `{"code":400,"message":"Your request is not valid.","errors":["The cloud router could not be read right now. Please retry."]}`},
		"500":  {500, `{"code":500,"message":"An error occurred while processing your request. Please try again later."}`},
		"503":  {503, `{"code":503,"message":"The router did not confirm this change in time. It may still apply."}`},
		"502":  {502, `error code: 502`},
	} {
		t.Run(name, func(t *testing.T) {
			fastDeleteRetries(t)
			calls := 0
			c := newSDKCoverageTestV3Client(t, func(w http.ResponseWriter, r *http.Request) {
				calls++
				if calls == 1 {
					w.WriteHeader(first.status)
					w.Write([]byte(first.body))
					return
				}
				w.Write([]byte(`{"code":200,"data":{}}`))
			})
			if err := c.DeleteRouterVRFTunnel(7, 8, 9); err != nil {
				t.Fatal(err)
			}
			if calls != 2 {
				t.Fatalf("calls = %d, want 2", calls)
			}
		})
	}
}

// A not-found on a retry is returned as not-found.
func TestV3DeleteRetryAfterLandedIsNotFound(t *testing.T) {
	fastDeleteRetries(t)
	calls := 0
	c := newSDKCoverageTestV3Client(t, func(w http.ResponseWriter, r *http.Request) {
		calls++
		if calls == 1 {
			w.WriteHeader(500)
			w.Write([]byte(`{"code":500,"message":"An error occurred"}`))
			return
		}
		w.WriteHeader(400)
		w.Write([]byte(`{"code":400,"data":{"tunnelId":"The tunnel does not exist"}}`))
	})
	if err := c.DeleteRouterVRFTunnel(7, 8, 9); !IsV3NotFound(err) {
		t.Fatalf("err = %v, want not found", err)
	}
}

func TestV3DeleteDoesNotRetryRefusals(t *testing.T) {
	fastDeleteRetries(t)
	calls := 0
	c := newSDKCoverageTestV3Client(t, func(w http.ResponseWriter, r *http.Request) {
		calls++
		w.WriteHeader(400)
		w.Write([]byte(`{"code":400,"errors":["This WireGuard interface is used by 1 BGP neighbor."],"error_details":{"bad_values":{"cascade":"x"}}}`))
	})
	err := c.DeleteRouterVRFInterface(7, 8, 9)
	if err == nil || calls != 1 || !strings.Contains(err.Error(), "cascade") {
		t.Fatalf("calls = %d err = %v, want one refused call", calls, err)
	}
}

func TestV3DeleteGivesUpAfterRetries(t *testing.T) {
	fastDeleteRetries(t)
	calls := 0
	c := newSDKCoverageTestV3Client(t, func(w http.ResponseWriter, r *http.Request) {
		calls++
		w.WriteHeader(500)
		w.Write([]byte(`{"code":500,"message":"An error occurred"}`))
	})
	if err := c.DeleteRouterVRFTunnel(7, 8, 9); err == nil || calls != 4 {
		t.Fatalf("calls = %d err = %v, want 4 calls then the error", calls, err)
	}
}
