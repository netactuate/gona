package gona

import (
	"encoding/json"
	"net/http"
	"testing"
)

const staticRouteListNestedBody = `{"code":200,"data":[
{"network":"10.10.0.0/16","via":{"interface":{"ipSecPeerId":5,"description":null,"name":"aws"}},"distance":null,"staticRouteId":11,"name":null,"description":"to aws"},
{"network":"10.20.0.0/16","via":{"tunnel":{"tunnelId":8,"description":null,"name":"gre1"}},"distance":20,"staticRouteId":12,"name":null,"description":null},
{"network":"10.30.0.0/16","via":{"interface":{"interfaceId":4,"description":"wg","name":"wg-a"}},"distance":null,"staticRouteId":13,"name":null,"description":null},
{"network":"10.40.0.0/16","via":{"nextHop":"10.0.0.1"},"distance":null,"staticRouteId":14,"name":null,"description":null}
]}`

func intPtrValue(p *int) interface{} {
	if p == nil {
		return nil
	}
	return *p
}

func TestListRouterStaticRoutesDecodesNestedVia(t *testing.T) {
	const path = "/cloud-routing/routers/7/config/vrfs/3/static-routes"
	c := newSDKCoverageTestV3Client(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != path {
			t.Fatalf("request = %s %s, want GET %s", r.Method, r.URL.Path, path)
		}
		w.Write([]byte(staticRouteListNestedBody))
	})

	routes, err := c.ListRouterStaticRoutes(7, 3)
	if err != nil {
		t.Fatal(err)
	}
	if len(routes) != 4 {
		t.Fatalf("routes = %+v, want 4", routes)
	}
	want := []struct {
		id                  int
		nextHop             string
		iface, peer, tunnel interface{}
	}{
		{id: 11, peer: 5},
		{id: 12, tunnel: 8},
		{id: 13, iface: 4},
		{id: 14, nextHop: "10.0.0.1"},
	}
	for i, w := range want {
		via := routes[i].Via
		if routes[i].RouteID != w.id || via.NextHop != w.nextHop {
			t.Errorf("route %d = %+v", w.id, routes[i])
		}
		if got := intPtrValue(via.ReadInterfaceID()); got != w.iface {
			t.Errorf("route %d interface = %v, want %v", w.id, got, w.iface)
		}
		if got := intPtrValue(via.ReadIPSecPeerID()); got != w.peer {
			t.Errorf("route %d ipsec peer = %v, want %v", w.id, got, w.peer)
		}
		if got := intPtrValue(via.ReadTunnelID()); got != w.tunnel {
			t.Errorf("route %d tunnel = %v, want %v", w.id, got, w.tunnel)
		}
		if via.InterfaceID != nil || via.TunnelID != nil || via.IPSecPeerID != nil {
			t.Errorf("route %d flat ids = %v %v %v, want nil", w.id, via.InterfaceID, via.TunnelID, via.IPSecPeerID)
		}
	}
	if routes[1].Distance == nil || *routes[1].Distance != 20 {
		t.Errorf("route 12 distance = %v, want 20", routes[1].Distance)
	}
}

// The Read accessors prefer the nested link and fall back to the flat fields.
func TestStaticRouteViaReadAccessorsFallBackToFlat(t *testing.T) {
	var via StaticRouteVia
	if err := json.Unmarshal([]byte(`{"interfaceId":4,"tunnelId":8,"ipSecPeerId":5}`), &via); err != nil {
		t.Fatal(err)
	}
	if intPtrValue(via.ReadInterfaceID()) != 4 || intPtrValue(via.ReadTunnelID()) != 8 || intPtrValue(via.ReadIPSecPeerID()) != 5 {
		t.Fatalf("flat via = %+v", via)
	}

	if err := json.Unmarshal([]byte(`{"interfaceId":4,"interface":{"interfaceId":6},"tunnel":{"tunnelId":9}}`), &via); err != nil {
		t.Fatal(err)
	}
	if intPtrValue(via.ReadInterfaceID()) != 6 || intPtrValue(via.ReadTunnelID()) != 9 {
		t.Fatalf("nested via = %+v", via)
	}

	if got := (StaticRouteVia{NextHop: "10.0.0.1"}); got.ReadInterfaceID() != nil || got.ReadTunnelID() != nil || got.ReadIPSecPeerID() != nil {
		t.Fatalf("next-hop via has ids: %+v", got)
	}
}

type staticRouteViaV044 struct {
	NextHop     string `json:"nextHop,omitempty"`
	InterfaceID *int   `json:"interfaceId,omitempty"`
	TunnelID    *int   `json:"tunnelId,omitempty"`
	IPSecPeerID *int   `json:"ipSecPeerId,omitempty"`
}

type staticRouteRequestV044 struct {
	Network     string             `json:"network"`
	Via         staticRouteViaV044 `json:"via"`
	Description string             `json:"description,omitempty"`
	Distance    *int               `json:"distance,omitempty"`
}

// Request bodies omit the nested fields.
func TestStaticRouteRequestBodiesUnchanged(t *testing.T) {
	id, dist := 4, 20
	for _, via := range []StaticRouteVia{
		{NextHop: "10.0.0.1"},
		{InterfaceID: &id},
		{TunnelID: &id},
		{IPSecPeerID: &id},
		{},
	} {
		old := staticRouteRequestV044{
			Network: "10.0.0.0/24", Description: "d", Distance: &dist,
			Via: staticRouteViaV044{NextHop: via.NextHop, InterfaceID: via.InterfaceID, TunnelID: via.TunnelID, IPSecPeerID: via.IPSecPeerID},
		}
		want, err := json.Marshal(old)
		if err != nil {
			t.Fatal(err)
		}
		create, err := json.Marshal(CreateRouterStaticRouteRequest{Network: "10.0.0.0/24", Via: via, Description: "d", Distance: &dist})
		if err != nil {
			t.Fatal(err)
		}
		update, err := json.Marshal(UpdateRouterStaticRouteRequest{Network: "10.0.0.0/24", Via: via, Description: "d", Distance: &dist})
		if err != nil {
			t.Fatal(err)
		}
		if string(create) != string(want) || string(update) != string(want) {
			t.Errorf("create = %s\nupdate = %s\nwant     %s", create, update, want)
		}
	}

	body, err := json.Marshal(CreateRouterStaticRouteRequest{Network: "10.0.0.0/24", Via: StaticRouteVia{TunnelID: &id}})
	if err != nil {
		t.Fatal(err)
	}
	if want := `{"network":"10.0.0.0/24","via":{"tunnelId":4}}`; string(body) != want {
		t.Fatalf("body = %s, want %s", body, want)
	}
}
