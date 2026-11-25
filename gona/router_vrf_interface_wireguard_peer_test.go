package gona

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
)

// A remote decodes from null or an object.
func TestWireguardPeerRemoteDecodesNullAndObject(t *testing.T) {
	var p RouterVRFInterfaceWireguardPeer
	if err := json.Unmarshal([]byte(`{"wireguardPeerId":1,"remote":null}`), &p); err != nil || p.Remote != nil {
		t.Fatalf("null remote: %+v, %v", p.Remote, err)
	}

	p = RouterVRFInterfaceWireguardPeer{}
	if err := json.Unmarshal([]byte(`{"wireguardPeerId":1,"remote":{"address":"203.0.113.5","port":51890}}`), &p); err != nil {
		t.Fatalf("object remote: %v", err)
	}
	if p.Remote == nil || p.Remote.Address != "203.0.113.5" || p.Remote.Port != 51890 {
		t.Fatalf("object remote = %+v, want 203.0.113.5 port 51890", p.Remote)
	}
}

func TestWireguardPeerRemoteDecodesAStringPort(t *testing.T) {
	var p RouterVRFInterfaceWireguardPeer
	if err := json.Unmarshal([]byte(`{"wireguardPeerId":985,"remote":{"address":"203.0.113.5","port":"51890"}}`), &p); err != nil {
		t.Fatalf("string port: %v", err)
	}
	if p.Remote == nil || p.Remote.Port != 51890 || p.Remote.String() != "203.0.113.5:51890" {
		t.Fatalf("remote = %+v, want 203.0.113.5:51890", p.Remote)
	}
}

func TestWireguardPeerRemoteRejectsABadPort(t *testing.T) {
	for _, body := range []string{
		`{"remote":{"address":"203.0.113.5","port":"abc"}}`,
		`{"remote":{"address":"203.0.113.5","port":true}}`,
		`{"remote":{"address":"203.0.113.5","port":{}}}`,
	} {
		var p RouterVRFInterfaceWireguardPeer
		if err := json.Unmarshal([]byte(body), &p); err == nil {
			t.Errorf("%s: want an error, got remote %+v", body, p.Remote)
		}
	}
}

func TestWireguardPeerCreateRequestMarshalsRemote(t *testing.T) {
	b, err := json.Marshal(CreateRouterVRFInterfaceWireguardPeerRequest{Remote: &WireguardPeerRemote{Address: "203.0.113.5", Port: 51890}})
	if err != nil {
		t.Fatal(err)
	}
	if want := `"remote":{"address":"203.0.113.5","port":51890}`; !strings.Contains(string(b), want) {
		t.Fatalf("body = %s, want it to contain %s", b, want)
	}

	// Without a remote the request sends "remote":null.
	b, err = json.Marshal(CreateRouterVRFInterfaceWireguardPeerRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if want := `"remote":null`; !strings.Contains(string(b), want) {
		t.Fatalf("body = %s, want it to contain %s", b, want)
	}
}

func TestCreateRouterVRFInterfaceWireguardPeerSendsRemoteObject(t *testing.T) {
	c := newSDKCoverageTestV3Client(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/cloud-routing/routers/1/config/vrfs/2/interfaces/3/wireguard-peers" {
			t.Fatalf("got %s %s", r.Method, r.URL.Path)
		}
		body, _ := io.ReadAll(r.Body)
		var got struct {
			Remote map[string]interface{} `json:"remote"`
		}
		if err := json.Unmarshal(body, &got); err != nil {
			t.Fatalf("body %s: %v", body, err)
		}
		if got.Remote["address"] != "2001:db8::1" || got.Remote["port"] != float64(51820) {
			t.Fatalf("remote = %v, want address 2001:db8::1 port 51820", got.Remote)
		}
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"code":200,"data":{"wireguardPeerId":985}}`))
	})

	remote, err := ParseWireguardPeerRemote("[2001:db8::1]:51820")
	if err != nil {
		t.Fatal(err)
	}
	resp, err := c.CreateRouterVRFInterfaceWireguardPeer(1, 2, 3, CreateRouterVRFInterfaceWireguardPeerRequest{Remote: remote})
	if err != nil || resp.WireguardPeerID != 985 {
		t.Fatalf("resp = %+v, err = %v", resp, err)
	}
}

// Interface reads decode embedded peers with a remote.
func TestGetRouterVRFInterfaceDecodesAPeerWithARemote(t *testing.T) {
	c := newSDKCoverageTestV3Client(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"code":200,"data":{"interfaceId":3,"name":"wg0","wireguardPort":51820,"peers":[{"wireguardPeerId":985,"allowedIps":[{"network":"10.9.0.2/32"}],"remote":{"address":"203.0.113.5","port":"51890"}},{"wireguardPeerId":986,"remote":null}]}}`))
	})

	iface, err := c.GetRouterVRFInterface(1, 2, 3)
	if err != nil {
		t.Fatalf("GetRouterVRFInterface error: %v", err)
	}
	if len(iface.Peers) != 2 || iface.Peers[0].Remote.String() != "203.0.113.5:51890" || iface.Peers[1].Remote != nil {
		t.Fatalf("peers = %+v", iface.Peers)
	}
}

func TestListRouterVRFInterfacesDecodesAPeerWithARemote(t *testing.T) {
	c := newSDKCoverageTestV3Client(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"code":200,"data":{"3":{"interfaceId":3,"name":"wg0","peers":[{"wireguardPeerId":985,"remote":{"address":"203.0.113.5","port":"51890"}}]}}}`))
	})

	ifaces, err := c.ListRouterVRFInterfaces(1, 2)
	if err != nil {
		t.Fatalf("ListRouterVRFInterfaces error: %v", err)
	}
	if got := ifaces["3"].Peers; len(got) != 1 || got[0].Remote.String() != "203.0.113.5:51890" {
		t.Fatalf("peers = %+v", got)
	}
}

func TestWireguardPeerSingleAllowedIPDecodesToOneEntry(t *testing.T) {
	var p RouterVRFInterfaceWireguardPeer
	if err := json.Unmarshal([]byte(`{"wireguardPeerId":1,"allowedIps":[{"network":"10.9.0.2/32"}]}`), &p); err != nil {
		t.Fatal(err)
	}
	if len(p.AllowedIPs) != 1 || p.AllowedIPs[0].Network != "10.9.0.2/32" {
		t.Fatalf("allowedIps = %+v, want one entry 10.9.0.2/32", p.AllowedIPs)
	}
}

func TestWireguardPeerRemoteParseAndStringRoundTrip(t *testing.T) {
	for _, tc := range []struct {
		in, address string
		port        int
	}{
		{"203.0.113.5:51890", "203.0.113.5", 51890},
		{"[2001:db8::1]:51820", "2001:db8::1", 51820},
		{"[::1]:1", "::1", 1},
		{"198.51.100.1:65535", "198.51.100.1", 65535},
	} {
		r, err := ParseWireguardPeerRemote(tc.in)
		if err != nil {
			t.Errorf("%q: %v", tc.in, err)
			continue
		}
		if r.Address != tc.address || r.Port != tc.port {
			t.Errorf("%q parsed to %+v", tc.in, r)
		}
		if got := r.String(); got != tc.in {
			t.Errorf("%q String() = %q", tc.in, got)
		}
	}

	var nilRemote *WireguardPeerRemote
	if got := nilRemote.String(); got != "" {
		t.Fatalf("nil String() = %q, want empty", got)
	}
}

func TestParseWireguardPeerRemoteRejects(t *testing.T) {
	for _, in := range []string{
		"",
		"203.0.113.5",
		"203.0.113.5:0",
		"203.0.113.5:65536",
		"203.0.113.5:x",
		"vpn.example.com:51820",
		"2001:db8::1:51820",
		"[2001:db8::1]",
	} {
		if r, err := ParseWireguardPeerRemote(in); err == nil {
			t.Errorf("%q should be rejected, got %+v", in, r)
		}
	}
}

func TestUpdateRouterVRFInterfaceWireguardPeerSendsPUT(t *testing.T) {
	c := newSDKCoverageTestV3Client(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPut || r.URL.Path != "/cloud-routing/routers/1/config/vrfs/2/interfaces/3/wireguard-peers/985" {
			t.Fatalf("got %s %s", r.Method, r.URL.Path)
		}
		body, _ := io.ReadAll(r.Body)
		var got map[string]interface{}
		if err := json.Unmarshal(body, &got); err != nil {
			t.Fatalf("body %s: %v", body, err)
		}
		if _, ok := got["publicKey"]; ok {
			t.Fatalf("body %s sends publicKey, which the PUT refuses", body)
		}
		remote, _ := got["remote"].(map[string]interface{})
		if remote["address"] != "203.0.113.5" || remote["port"] != float64(51890) {
			t.Fatalf("remote = %v", got["remote"])
		}
		if got["persistentKeepalive"] != float64(0) || got["preSharedKey"] != "" || got["name"] != "wg-a" || got["description"] != nil {
			t.Fatalf("body = %s", body)
		}
		if _, ok := got["description"]; !ok {
			t.Fatalf("body %s must send description (null clears it)", body)
		}
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"code":200,"data":{"wireguardPeerId":985}}`))
	})

	name, psk, keepalive := "wg-a", "", 0
	resp, err := c.UpdateRouterVRFInterfaceWireguardPeer(1, 2, 3, 985, UpdateRouterVRFInterfaceWireguardPeerRequest{
		AllowedIPs:          []WireguardPeerAllowedIP{{Network: "10.9.0.2/32"}},
		Remote:              &WireguardPeerRemote{Address: "203.0.113.5", Port: 51890},
		Name:                &name,
		PreSharedKey:        &psk,
		PersistentKeepalive: &keepalive,
	})
	if err != nil || resp.WireguardPeerID != 985 {
		t.Fatalf("resp = %+v, err = %v", resp, err)
	}
}

// An update omits an unset pre-shared key and keepalive and sends remote as null.
func TestUpdateWireguardPeerRequestOmitsUnsetKeepFields(t *testing.T) {
	b, err := json.Marshal(UpdateRouterVRFInterfaceWireguardPeerRequest{AllowedIPs: []WireguardPeerAllowedIP{{Network: "10.9.0.2/32"}}})
	if err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"preSharedKey", "persistentKeepalive", "publicKey"} {
		if strings.Contains(string(b), `"`+key+`"`) {
			t.Errorf("body = %s, want no %s", b, key)
		}
	}
	if !strings.Contains(string(b), `"remote":null`) || !strings.Contains(string(b), `"name":null`) {
		t.Fatalf("body = %s, want remote and name null", b)
	}
}

func TestListRouterVRFInterfaceWireguardPeers(t *testing.T) {
	c := newSDKCoverageTestV3Client(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/cloud-routing/routers/1/config/vrfs/2/interfaces/3/wireguard-peers" {
			t.Fatalf("got %s %s", r.Method, r.URL.Path)
		}
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"code":200,"data":[{"wireguardPeerId":985,"persistentKeepalive":25,"remote":{"address":"203.0.113.5","port":"51890"}},{"wireguardPeerId":986,"persistentKeepalive":0,"remote":null}]}`))
	})

	peers, err := c.ListRouterVRFInterfaceWireguardPeers(1, 2, 3)
	if err != nil {
		t.Fatal(err)
	}
	if len(peers) != 2 || peers[0].Remote.String() != "203.0.113.5:51890" || *peers[0].PersistentKeepalive != 25 || *peers[1].PersistentKeepalive != 0 {
		t.Fatalf("peers = %+v", peers)
	}
}
