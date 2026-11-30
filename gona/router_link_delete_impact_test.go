package gona

import (
	"net/http"
	"testing"
)

func TestGetRouterLinkDeleteImpactPathsAndShape(t *testing.T) {
	body := `{"code":200,"data":{"dependents":{
		"bgpNeighbors":[{"id":41,"address":"10.0.0.2","name":null,"label":"BGP neighbor 10.0.0.2"}],
		"staticRoutes":[{"id":"42","network":"192.0.2.0/24","label":"Static route 192.0.2.0/24"},{"id":null,"network":"198.51.100.0/24","label":"Static route 198.51.100.0/24"}],
		"natRules":[{"id":43,"kind":"snat","label":"Outbound NAT rule out"}]},
		"blockedBy":["Configuration vrf name blue protocols ospf interface tun3"]}}`

	cases := []struct {
		name string
		path string
		call func(*V3Client) (*RouterLinkDeleteImpact, error)
	}{
		{"tunnel", "/cloud-routing/routers/7/config/vrfs/8/tunnels/9/delete-impact", func(c *V3Client) (*RouterLinkDeleteImpact, error) {
			return c.GetRouterVRFTunnelDeleteImpact(7, 8, 9)
		}},
		{"ipsec peer", "/cloud-routing/routers/7/config/vrfs/8/ipSec/peers/9/delete-impact", func(c *V3Client) (*RouterLinkDeleteImpact, error) {
			return c.GetRouterVRFIPSecPeerDeleteImpact(7, 8, 9)
		}},
		{"interface", "/cloud-routing/routers/7/config/vrfs/8/interfaces/9/delete-impact", func(c *V3Client) (*RouterLinkDeleteImpact, error) {
			return c.GetRouterVRFInterfaceDeleteImpact(7, 8, 9)
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var gotPath, gotMethod string
			c := newSDKCoverageTestV3Client(t, func(w http.ResponseWriter, r *http.Request) {
				gotPath, gotMethod = r.URL.Path, r.Method
				w.Write([]byte(body))
			})
			impact, err := tc.call(c)
			if err != nil {
				t.Fatal(err)
			}
			if gotMethod != http.MethodGet || gotPath != tc.path {
				t.Errorf("request = %s %s, want GET %s", gotMethod, gotPath, tc.path)
			}
			all := impact.Dependents.All()
			if len(all) != 4 || all[0].ID != "41" || all[1].ID != "42" || all[2].ID != "" || all[3].ID != "43" {
				t.Fatalf("dependents = %+v, want ids 41, 42, none, 43", all)
			}
			if all[0].Label != "BGP neighbor 10.0.0.2" || all[3].Kind != "snat" {
				t.Errorf("dependents = %+v", all)
			}
			if len(impact.BlockedBy) != 1 || impact.Empty() {
				t.Errorf("blockedBy = %v, empty = %v", impact.BlockedBy, impact.Empty())
			}
		})
	}
}

func TestRouterLinkDeleteImpactEmpty(t *testing.T) {
	c := newSDKCoverageTestV3Client(t, func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"code":200,"data":{"dependents":{"bgpNeighbors":[],"staticRoutes":[],"natRules":[]},"blockedBy":[]}}`))
	})
	impact, err := c.GetRouterVRFTunnelDeleteImpact(7, 8, 9)
	if err != nil {
		t.Fatal(err)
	}
	if !impact.Empty() {
		t.Errorf("impact = %+v, want empty", impact)
	}
}

// A missing link is not-found.
func TestRouterLinkDeleteImpactMissingLinkIsNotFound(t *testing.T) {
	c := newSDKCoverageTestV3Client(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte(`{"code":400,"message":"Bad Request","data":{"tunnelId":"This does not exist in the cloud router configuration or the VRF."}}`))
	})
	_, err := c.GetRouterVRFTunnelDeleteImpact(7, 8, 9)
	if !IsV3NotFound(err) {
		t.Fatalf("err = %v, want not found", err)
	}
}

func TestDeleteRouterLinkCascadeSendsCascade(t *testing.T) {
	cases := []struct {
		path string
		call func(*V3Client) error
	}{
		{"/cloud-routing/routers/7/config/vrfs/8/tunnels/9", func(c *V3Client) error { return c.DeleteRouterVRFTunnelCascade(7, 8, 9) }},
		{"/cloud-routing/routers/7/config/vrfs/8/ipSec/peers/9", func(c *V3Client) error { return c.DeleteRouterVRFIPSecPeerCascade(7, 8, 9) }},
		{"/cloud-routing/routers/7/config/vrfs/8/interfaces/9", func(c *V3Client) error { return c.DeleteRouterVRFInterfaceCascade(7, 8, 9) }},
	}
	for _, tc := range cases {
		var gotMethod, gotPath, gotCascade string
		c := newSDKCoverageTestV3Client(t, func(w http.ResponseWriter, r *http.Request) {
			gotMethod, gotPath, gotCascade = r.Method, r.URL.Path, r.URL.Query().Get("cascade")
			w.Write([]byte(`{"code":200,"data":{}}`))
		})
		if err := tc.call(c); err != nil {
			t.Fatal(err)
		}
		if gotMethod != http.MethodDelete || gotPath != tc.path || gotCascade != "true" {
			t.Errorf("request = %s %s cascade=%q, want DELETE %s cascade=true", gotMethod, gotPath, gotCascade, tc.path)
		}
	}
}

func TestCascadedChildReadIsNotFound(t *testing.T) {
	c := newSDKCoverageTestV3Client(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte(`{"code":400,"message":"Your request is not valid.","errors":["Could not find the configuration by this ID."],"error_details":{"bad_values":{"neighborId":"Could not find the configuration by this ID."}}}`))
	})
	if _, err := c.GetRouterVRFBGPNeighbor(7, 8, 9); !IsV3NotFound(err) {
		t.Fatalf("err = %v, want not found", err)
	}
}
