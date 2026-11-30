package gona

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestRouterVRFTunnelDecodesSourceAndEncapsulation(t *testing.T) {
	var tun RouterVRFTunnel
	if err := json.Unmarshal([]byte(`{"tunnelId":4,"sourceAddress":"198.51.100.7","encapsulation":"gretap","endpointAddress":{"source":"198.51.100.7","remote":"203.0.113.9"}}`), &tun); err != nil {
		t.Fatal(err)
	}
	if tun.SourceAddress == nil || *tun.SourceAddress != "198.51.100.7" || tun.Encapsulation == nil || *tun.Encapsulation != "gretap" {
		t.Fatalf("tunnel = %+v, want source 198.51.100.7 and gretap", tun)
	}

	tun = RouterVRFTunnel{}
	if err := json.Unmarshal([]byte(`{"tunnelId":4,"endpointAddress":{"source":"198.51.100.1","remote":"203.0.113.9"}}`), &tun); err != nil {
		t.Fatal(err)
	}
	if tun.SourceAddress != nil || tun.Encapsulation != nil {
		t.Fatalf("without source and encapsulation: source %v, encapsulation %v, want nil", tun.SourceAddress, tun.Encapsulation)
	}
}

// sourceAddress and encapsulation are omitted when nil.
func TestUpdateRouterVRFTunnelRequestSendsSourceAndEncapsulationOnlyWhenSet(t *testing.T) {
	req := UpdateRouterVRFTunnelRequest{IPKey: 5, Name: "t1", MTU: 1400, EndpointAddress: UpdateRouterVRFTunnelEndpoint{Remote: "203.0.113.9"}}
	b, err := json.Marshal(req)
	if err != nil {
		t.Fatal(err)
	}
	if want := `{"ipKey":5,"name":"t1","description":null,"mtu":1400,"ipv4Cidr":null,"ipv6Cidr":null,"endpointAddress":{"remote":"203.0.113.9"}}`; string(b) != want {
		t.Fatalf("body = %s\nwant   %s", b, want)
	}

	src, encap := "198.51.100.7", "gretap"
	req.SourceAddress, req.Encapsulation = &src, &encap
	b, err = json.Marshal(req)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`"sourceAddress":"198.51.100.7"`, `"encapsulation":"gretap"`} {
		if !strings.Contains(string(b), want) {
			t.Errorf("body = %s, want it to contain %s", b, want)
		}
	}
}

func TestCreateRouterVRFTunnelRequestSendsSourceAndEncapsulationOnlyWhenSet(t *testing.T) {
	req := CreateRouterVRFTunnelRequest{IPKey: 5, Name: "t1", MTU: 1400, EndpointAddress: CreateRouterVRFTunnelEndpoint{Remote: "203.0.113.9"}}
	b, err := json.Marshal(req)
	if err != nil {
		t.Fatal(err)
	}
	if want := `{"ipKey":5,"name":"t1","description":null,"mtu":1400,"ipv4Cidr":null,"ipv6Cidr":null,"endpointAddress":{"remote":"203.0.113.9"}}`; string(b) != want {
		t.Fatalf("body = %s\nwant   %s", b, want)
	}

	src, encap := "198.51.100.7", "gretap"
	req.SourceAddress, req.Encapsulation = &src, &encap
	b, err = json.Marshal(req)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`"sourceAddress":"198.51.100.7"`, `"encapsulation":"gretap"`} {
		if !strings.Contains(string(b), want) {
			t.Errorf("body = %s, want it to contain %s", b, want)
		}
	}
}
