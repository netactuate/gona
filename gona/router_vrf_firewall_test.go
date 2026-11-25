package gona

import (
	"io"
	"net/http"
	"strings"
	"testing"
)

const (
	firewallRulesetsPath = "/cloud-routing/routers/7/config/vrfs/8/firewall/rulesets"
	firewallBindingsPath = "/cloud-routing/routers/7/config/vrfs/8/firewall/bindings"
)

func firewallBoolPtr(v bool) *bool { return &v }

const firewallRulesetList = `{"code":200,"data":[
	{"rulesetId":9,"name":"web","description":"edge","defaultAction":"drop","rules":[
		{"action":"accept","protocol":"6","destination":{"address":"10.0.0.0/24","port":"1000-2000"},"number":10,"state":[],"log":true,"description":"tcp in"},
		{"action":"accept","number":20,"state":["established","related"],"log":false}],
	 "bindings":[{"id":11,"field":"bindingId","vrfId":8,"rulesetId":9,"interfaceId":2,"direction":"in","interfaceName":"dum1","bindingId":11,"number":1011,"chain":"forward"}]},
	{"rulesetId":12,"name":null,"description":null,"defaultAction":"accept","rules":[],"bindings":[]}]}`

// Request bodies omit unset fields.
func TestRouterVRFFirewallRulesetSendsExactBody(t *testing.T) {
	description := "edge"
	cases := []struct {
		name   string
		method string
		req    CreateRouterVRFFirewallRulesetRequest
		want   string
	}{
		{
			name:   "empty create",
			method: http.MethodPost,
			req:    CreateRouterVRFFirewallRulesetRequest{Name: "web", DefaultAction: "accept"},
			want:   `{"name":"web","defaultAction":"accept","rules":[]}`,
		},
		{
			name:   "full update with confirmDrop",
			method: http.MethodPut,
			req: CreateRouterVRFFirewallRulesetRequest{
				Name: "web", Description: &description, DefaultAction: "drop", ConfirmDrop: firewallBoolPtr(true),
				Rules: []RouterVRFFirewallRule{
					{Number: 10, Action: "accept", Protocol: "tcp", Source: &RouterVRFFirewallMatch{Address: "192.0.2.0/24"},
						Destination: &RouterVRFFirewallMatch{Address: "10.0.0.0/24", Port: "1000-2000"}, Log: true, Description: "tcp in"},
					{Number: 20, Action: "accept", State: []string{"established", "related"}},
					{Number: 30, Action: "drop"},
				},
			},
			want: `{"name":"web","description":"edge","defaultAction":"drop","rules":[` +
				`{"number":10,"action":"accept","protocol":"tcp","source":{"address":"192.0.2.0/24"},"destination":{"address":"10.0.0.0/24","port":"1000-2000"},"log":true,"description":"tcp in"},` +
				`{"number":20,"action":"accept","state":["established","related"]},` +
				`{"number":30,"action":"drop"}],"confirmDrop":true}`,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var body string
			c := newSDKCoverageTestV3Client(t, func(w http.ResponseWriter, r *http.Request) {
				wantPath := firewallRulesetsPath
				if tc.method == http.MethodPut {
					wantPath += "/9"
				}
				if r.Method != tc.method || r.URL.Path != wantPath {
					t.Fatalf("request = %s %s, want %s %s", r.Method, r.URL.Path, tc.method, wantPath)
				}
				b, _ := io.ReadAll(r.Body)
				body = string(b)
				w.Write([]byte(`{"code":200,"data":{"rulesetId":9}}`))
			})

			if tc.method == http.MethodPost {
				resp, err := c.CreateRouterVRFFirewallRuleset(7, 8, tc.req)
				if err != nil {
					t.Fatal(err)
				}
				if resp.RulesetID != 9 {
					t.Errorf("rulesetId = %d, want 9", resp.RulesetID)
				}
			} else if err := c.UpdateRouterVRFFirewallRuleset(7, 8, 9, tc.req); err != nil {
				t.Fatal(err)
			}
			if body != tc.want {
				t.Errorf("body = %s\nwant   %s", body, tc.want)
			}
		})
	}
}

// An update with no rules sends rules:[].
func TestUpdateRouterVRFFirewallRulesetSendsEmptyRules(t *testing.T) {
	var body string
	c := newSDKCoverageTestV3Client(t, func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		body = string(b)
		w.Write([]byte(`{"code":200,"data":{"rulesetId":9}}`))
	})
	if err := c.UpdateRouterVRFFirewallRuleset(7, 8, 9, UpdateRouterVRFFirewallRulesetRequest{Name: "web", DefaultAction: "accept"}); err != nil {
		t.Fatal(err)
	}
	if want := `{"name":"web","defaultAction":"accept","rules":[]}`; body != want {
		t.Errorf("body = %s\nwant   %s", body, want)
	}
}

func TestCreateRouterVRFFirewallBindingSendsExactBody(t *testing.T) {
	id := 3
	cases := []struct {
		name string
		req  CreateRouterVRFFirewallBindingRequest
		want string
	}{
		{"interface", CreateRouterVRFFirewallBindingRequest{RulesetID: 9, Direction: "in", InterfaceID: &id},
			`{"rulesetId":9,"direction":"in","interfaceId":3}`},
		{"tunnel with confirmDrop", CreateRouterVRFFirewallBindingRequest{RulesetID: 9, Direction: "local", TunnelID: &id, ConfirmDrop: firewallBoolPtr(true)},
			`{"rulesetId":9,"direction":"local","tunnelId":3,"confirmDrop":true}`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var body string
			c := newSDKCoverageTestV3Client(t, func(w http.ResponseWriter, r *http.Request) {
				if r.Method != http.MethodPost || r.URL.Path != firewallBindingsPath {
					t.Fatalf("request = %s %s, want POST %s", r.Method, r.URL.Path, firewallBindingsPath)
				}
				b, _ := io.ReadAll(r.Body)
				body = string(b)
				w.Write([]byte(`{"code":200,"data":{"bindingId":11}}`))
			})
			resp, err := c.CreateRouterVRFFirewallBinding(7, 8, tc.req)
			if err != nil {
				t.Fatal(err)
			}
			if resp.BindingID != 11 {
				t.Errorf("bindingId = %d, want 11", resp.BindingID)
			}
			if body != tc.want {
				t.Errorf("body = %s\nwant   %s", body, tc.want)
			}
		})
	}
}

func TestGetRouterVRFFirewallRulesetDecodesList(t *testing.T) {
	c := newSDKCoverageTestV3Client(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != firewallRulesetsPath {
			t.Fatalf("request = %s %s, want GET %s (the list, never the single GET)", r.Method, r.URL.Path, firewallRulesetsPath)
		}
		w.Write([]byte(firewallRulesetList))
	})

	rs, err := c.GetRouterVRFFirewallRuleset(7, 8, 9)
	if err != nil {
		t.Fatal(err)
	}
	if rs.Name == nil || *rs.Name != "web" || rs.Description == nil || *rs.Description != "edge" || rs.DefaultAction != "drop" {
		t.Errorf("ruleset = %+v", rs)
	}
	if len(rs.Rules) != 2 {
		t.Fatalf("rules = %+v", rs.Rules)
	}
	r := rs.Rules[0]
	if r.Number != 10 || r.Protocol != "6" || r.Destination == nil || r.Destination.Port != "1000-2000" || r.Destination.Address != "10.0.0.0/24" || !r.Log || r.Source != nil || len(r.State) != 0 {
		t.Errorf("rule 10 = %+v", r)
	}
	if got := strings.Join(rs.Rules[1].State, ","); got != "established,related" || rs.Rules[1].Log {
		t.Errorf("rule 20 = %+v", rs.Rules[1])
	}
	if len(rs.Bindings) != 1 || rs.Bindings[0].BindingID != 11 {
		t.Errorf("bindings = %+v", rs.Bindings)
	}

	unnamed, err := c.GetRouterVRFFirewallRuleset(7, 8, 12)
	if err != nil {
		t.Fatal(err)
	}
	if unnamed.Name != nil || unnamed.Description != nil || len(unnamed.Rules) != 0 {
		t.Errorf("ruleset 12 = %+v", unnamed)
	}
}

func TestGetRouterVRFFirewallBindingDecodesList(t *testing.T) {
	c := newSDKCoverageTestV3Client(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != firewallBindingsPath {
			t.Fatalf("request = %s %s, want GET %s", r.Method, r.URL.Path, firewallBindingsPath)
		}
		w.Write([]byte(`{"code":200,"data":[
			{"id":11,"field":"bindingId","vrfId":8,"rulesetId":9,"interfaceId":2,"direction":"in","interfaceName":"dum1","bindingId":11,"number":1011,"chain":"forward"},
			{"id":12,"field":"bindingId","vrfId":8,"rulesetId":9,"tunnelId":4,"direction":"local","interfaceName":"tun4","bindingId":12,"number":1012,"chain":"input"}]}`))
	})

	b, err := c.GetRouterVRFFirewallBinding(7, 8, 11)
	if err != nil {
		t.Fatal(err)
	}
	if b.RulesetID != 9 || b.InterfaceID == nil || *b.InterfaceID != 2 || b.TunnelID != nil || b.Direction != "in" || b.Chain != "forward" || b.Number != 1011 {
		t.Errorf("binding 11 = %+v", b)
	}
	b, err = c.GetRouterVRFFirewallBinding(7, 8, 12)
	if err != nil {
		t.Fatal(err)
	}
	if b.TunnelID == nil || *b.TunnelID != 4 || b.InterfaceID != nil || b.Direction != "local" {
		t.Errorf("binding 12 = %+v", b)
	}
}

// Missing rulesets, bindings, routers and VRFs are not-found; a 500 is not.
func TestGetRouterVRFFirewallNotFound(t *testing.T) {
	missing := newSDKCoverageTestV3Client(t, func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"code":200,"data":[]}`))
	})
	if _, err := missing.GetRouterVRFFirewallRuleset(7, 8, 9); !IsV3NotFound(err) {
		t.Errorf("missing ruleset: err = %v, want V3NotFoundError", err)
	}
	if _, err := missing.GetRouterVRFFirewallBinding(7, 8, 11); !IsV3NotFound(err) {
		t.Errorf("missing binding: err = %v, want V3NotFoundError", err)
	}

	for _, tc := range []struct {
		code int
		body string
	}{
		{404, `{"code":404,"message":"The cloud router does not exist."}`},
		{400, `{"code":400,"message":"Your request is not valid.","errors":["This VRF does not exist."]}`},
	} {
		c := newSDKCoverageTestV3Client(t, func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(tc.code)
			w.Write([]byte(tc.body))
		})
		if _, err := c.GetRouterVRFFirewallRuleset(7, 8, 9); !IsV3NotFound(err) {
			t.Errorf("ruleset %d: err = %v, want V3NotFoundError", tc.code, err)
		}
		if _, err := c.GetRouterVRFFirewallBinding(7, 8, 11); !IsV3NotFound(err) {
			t.Errorf("binding %d: err = %v, want V3NotFoundError", tc.code, err)
		}
	}

	c := newSDKCoverageTestV3Client(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(500)
		w.Write([]byte(`{"code":500,"message":"An error occurred while processing your request."}`))
	})
	if _, err := c.GetRouterVRFFirewallRuleset(7, 8, 9); err == nil || IsV3NotFound(err) {
		t.Errorf("500: err = %v, want an error that is not not-found", err)
	}
}

// Deletes use the item paths; a 400 is not a not-found.
func TestDeleteRouterVRFFirewall(t *testing.T) {
	var paths []string
	c := newSDKCoverageTestV3Client(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodDelete {
			t.Fatalf("method = %s, want DELETE", r.Method)
		}
		paths = append(paths, r.URL.Path)
		w.Write([]byte(`{"code":200,"data":{"rulesetId":9}}`))
	})
	if err := c.DeleteRouterVRFFirewallRuleset(7, 8, 9); err != nil {
		t.Fatal(err)
	}
	if err := c.DeleteRouterVRFFirewallBinding(7, 8, 11); err != nil {
		t.Fatal(err)
	}
	if want := firewallRulesetsPath + "/9," + firewallBindingsPath + "/11"; strings.Join(paths, ",") != want {
		t.Errorf("paths = %v, want %s", paths, want)
	}

	bound := newSDKCoverageTestV3Client(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(400)
		w.Write([]byte(`{"code":400,"message":"Your request is not valid.","errors":["Remove bindings 11 first."]}`))
	})
	err := bound.DeleteRouterVRFFirewallRuleset(7, 8, 9)
	if err == nil || IsV3NotFound(err) || !strings.Contains(err.Error(), "Remove bindings 11 first.") {
		t.Errorf("bound delete: err = %v, want the API's refusal", err)
	}
}
