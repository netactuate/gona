package gona

import (
	"encoding/json"
	"net/http"
	"testing"
)

func TestFirewallRuleProtocolNumber(t *testing.T) {
	var rules []FirewallRule
	body := `[{"id":1,"match_criteria":{"protocol":"tcp","destination_port_start":22}},
		{"id":2,"match_criteria":{"protocol":47}},
		{"id":3,"match_criteria":{"protocol":"sctp"}},
		{"id":4,"match_criteria":{}},
		{"id":5,"match_criteria":{"protocol":null}}]`
	if err := json.Unmarshal([]byte(body), &rules); err != nil {
		t.Fatalf("decode: %v", err)
	}
	for i, want := range []string{"tcp", "47", "sctp", "", ""} {
		if got := rules[i].MatchCriteria.Protocol; got != want {
			t.Fatalf("rule %d: protocol %q, want %q", i+1, got, want)
		}
	}
	if p := rules[0].MatchCriteria.DestinationPortStart; p == nil || *p != 22 {
		t.Fatalf("other fields not decoded: %+v", rules[0].MatchCriteria)
	}
}

func TestUpdateFirewallRuleSendsEmptyAdminComment(t *testing.T) {
	var body map[string]interface{}
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		json.NewDecoder(r.Body).Decode(&body)
		w.Write([]byte(`{"result":"success","code":200,"data":{"id":5}}`))
	})
	if _, err := c.UpdateFirewallRule(1, 5, &CreateFirewallRuleRequest{IPVersion: "IPv4", Action: "ACCEPT"}); err != nil {
		t.Fatalf("UpdateFirewallRule: %v", err)
	}
	v, ok := body["admin_comment"]
	if !ok || v != "" {
		t.Fatalf("admin_comment must be sent empty to clear it: %v", body)
	}
}
