package gona

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestBGPNeighborDecodesTimersAndBFD(t *testing.T) {
	var n RouterVRFBGPNeighbor
	if err := json.Unmarshal([]byte(`{"neighborId":3,"timers":{"keepalive":10,"holdtime":0},"bfd":{"enabled":true}}`), &n); err != nil {
		t.Fatal(err)
	}
	if n.Timers == nil || n.Timers.Keepalive != 10 || n.Timers.Holdtime != 0 {
		t.Fatalf("timers = %+v, want keepalive 10 holdtime 0", n.Timers)
	}
	if n.BFD == nil || !n.BFD.Enabled {
		t.Fatalf("bfd = %+v, want enabled", n.BFD)
	}

	for _, body := range []string{`{"neighborId":3,"timers":null,"bfd":{"enabled":false}}`, `{"neighborId":3}`} {
		n = RouterVRFBGPNeighbor{}
		if err := json.Unmarshal([]byte(body), &n); err != nil {
			t.Fatal(err)
		}
		if n.Timers != nil {
			t.Errorf("%s: timers = %+v, want nil", body, n.Timers)
		}
	}
	if n.BFD != nil {
		t.Errorf("without timers or bfd: bfd = %+v, want nil", n.BFD)
	}
}

// Timers and BFD are sent only when set, including a holdtime of 0 and BFD off.
func TestUpdateBGPNeighborRequestSendsTimersAndBFDOnlyWhenSet(t *testing.T) {
	req := UpdateRouterVRFBGPNeighborRequest{Address: "192.0.2.1", ASN: BGPNeighborASN{Remote: 65001}}
	b, err := json.Marshal(req)
	if err != nil {
		t.Fatal(err)
	}
	if want := `{"address":"192.0.2.1","isShutdown":false,"doAsOverride":false,"doNextHelpSelf":false,"enabledIpVersion":{"ipv4":false,"ipv6":false},"asn":{"remote":65001}}`; string(b) != want {
		t.Fatalf("body = %s\nwant   %s", b, want)
	}

	req.Timers = &BGPNeighborTimers{Keepalive: 10, Holdtime: 0}
	req.BFD = &BGPNeighborBFD{Enabled: false}
	b, err = json.Marshal(req)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`"timers":{"keepalive":10,"holdtime":0}`, `"bfd":{"enabled":false}`} {
		if !strings.Contains(string(b), want) {
			t.Errorf("body = %s, want it to contain %s", b, want)
		}
	}
}

func TestCreateBGPNeighborRequestSendsTimersAndBFDOnlyWhenSet(t *testing.T) {
	req := CreateRouterVRFBGPNeighborRequest{Address: "192.0.2.1", ASN: BGPNeighborASN{Remote: 65001}}
	b, err := json.Marshal(req)
	if err != nil {
		t.Fatal(err)
	}
	if want := `{"address":"192.0.2.1","isShutdown":false,"doAsOverride":false,"doNextHelpSelf":false,"enabledIpVersion":{"ipv4":false,"ipv6":false},"asn":{"remote":65001}}`; string(b) != want {
		t.Fatalf("body = %s\nwant   %s", b, want)
	}

	req.Timers = &BGPNeighborTimers{Keepalive: 10, Holdtime: 30}
	req.BFD = &BGPNeighborBFD{Enabled: true}
	b, err = json.Marshal(req)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`"timers":{"keepalive":10,"holdtime":30}`, `"bfd":{"enabled":true}`} {
		if !strings.Contains(string(b), want) {
			t.Errorf("body = %s, want it to contain %s", b, want)
		}
	}
}
