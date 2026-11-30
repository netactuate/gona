package gona

import (
	"encoding/json"
	"testing"
)

// A match sends only the target that is set.
func TestNATMatchSendsOnlyTheSetTarget(t *testing.T) {
	for _, c := range []struct {
		match RouterVRFNATMatch
		want  string
	}{
		{RouterVRFNATMatch{InterfaceID: 12, Network: "10.0.0.0/24"}, `{"interfaceId":12,"network":"10.0.0.0/24"}`},
		{RouterVRFNATMatch{TunnelID: 4, Network: "10.0.0.0/24"}, `{"tunnelId":4,"network":"10.0.0.0/24"}`},
		{RouterVRFNATMatch{IPSecPeerID: 9, Network: "10.0.0.0/24"}, `{"ipSecPeerId":9,"network":"10.0.0.0/24"}`},
		{RouterVRFNATMatch{IsPublicInterface: true, Network: "10.0.0.0/24", Port: &VPCPortRange{Start: 80}}, `{"isPublicInterface":true,"network":"10.0.0.0/24","port":{"start":80}}`},
	} {
		b, err := json.Marshal(CreateRouterVRFSNATRuleRequest{IPVersion: 4, Protocol: "ALL", Match: &c.match})
		if err != nil {
			t.Fatal(err)
		}
		if want := `{"ipVersion":4,"protocol":"ALL","match":` + c.want + `,"translation":null}`; string(b) != want {
			t.Errorf("SNAT body = %s\nwant       %s", b, want)
		}
		b, err = json.Marshal(UpdateRouterVRFDNATRuleRequest{IPVersion: 4, Protocol: "ALL", Match: &c.match})
		if err != nil {
			t.Fatal(err)
		}
		if want := `{"ipVersion":4,"protocol":"ALL","description":"","match":` + c.want + `}`; string(b) != want {
			t.Errorf("DNAT body = %s\nwant       %s", b, want)
		}
	}
}

func TestNATRuleDecodesEachMatchTarget(t *testing.T) {
	for _, c := range []struct {
		match string
		want  RouterVRFNATMatch
	}{
		{`{"interfaceId":12,"tunnelId":null,"ipSecPeerId":null,"isPublicInterface":false,"network":"10.0.0.0/24","port":null}`, RouterVRFNATMatch{InterfaceID: 12, Network: "10.0.0.0/24"}},
		{`{"interfaceId":null,"tunnelId":4,"ipSecPeerId":null,"isPublicInterface":false,"network":"10.0.0.0/24","port":null}`, RouterVRFNATMatch{TunnelID: 4, Network: "10.0.0.0/24"}},
		{`{"interfaceId":null,"tunnelId":null,"ipSecPeerId":9,"isPublicInterface":false,"network":"10.0.0.0/24","port":null}`, RouterVRFNATMatch{IPSecPeerID: 9, Network: "10.0.0.0/24"}},
		{`{"interfaceId":null,"tunnelId":null,"ipSecPeerId":null,"isPublicInterface":true,"network":"10.0.0.0/24","port":null}`, RouterVRFNATMatch{IsPublicInterface: true, Network: "10.0.0.0/24"}},
		{`{"interfaceId":12,"network":"10.0.0.0/24"}`, RouterVRFNATMatch{InterfaceID: 12, Network: "10.0.0.0/24"}},
	} {
		var s RouterVRFSNATRule
		if err := json.Unmarshal([]byte(`{"snatRuleId":3,"protocol":"ALL","match":`+c.match+`}`), &s); err != nil {
			t.Fatal(err)
		}
		if s.Match == nil || *s.Match != c.want {
			t.Errorf("SNAT %s: match = %+v, want %+v", c.match, s.Match, c.want)
		}
		var d RouterVRFDNATRule
		if err := json.Unmarshal([]byte(`{"dnatRuleId":3,"protocol":"ALL","match":`+c.match+`}`), &d); err != nil {
			t.Fatal(err)
		}
		if d.Match == nil || *d.Match != c.want {
			t.Errorf("DNAT %s: match = %+v, want %+v", c.match, d.Match, c.want)
		}
	}
}
