package gona

import (
	"encoding/json"
	"io"
	"net/http"
	"testing"
)

// Create sends JSON with every grant list; permissions as {"key":{"scope":N}}.
func TestCreateFederatedIdentityBody(t *testing.T) {
	var body map[string]interface{}
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/iam/federated-identities" || r.Header.Get("Content-Type") != "application/json" {
			t.Fatalf("request: %s %s %s", r.Method, r.URL.Path, r.Header.Get("Content-Type"))
		}
		b, _ := io.ReadAll(r.Body)
		json.Unmarshal(b, &body)
		w.Write([]byte(`{"result":"success","code":200,"data":{"id":7,"public_id":"abc","audience":"https://x/api/iam/federation/abc",
			"permissions":[{"permission_key":"cloud.server.read","scope":20}],"acls":[{"cidr":"192.0.2.0/24","description":""}],
			"resources":[{"type":"vpc","resource_id":5}],"role_ids":[6],"last_used_at":null,"last_exchange":null}}`))
	})

	got, err := c.CreateFederatedIdentity(&FederatedIdentityRequest{
		Name: "ci", TokenType: "google_id_token", Subject: "123", TokenTTL: 900,
		RoleIDs:     []int{6},
		Permissions: FederatedIdentityPermissionGrants{"cloud.server.read": 20},
		ACLs:        []FederatedIdentityACL{{CIDR: "192.0.2.0/24"}},
		Resources:   []FederatedIdentityResourceGrant{{Type: "vpc", ID: 5}},
	})
	if err != nil {
		t.Fatal(err)
	}
	perms, _ := body["permissions"].(map[string]interface{})
	if body["subject"] != "123" || body["token_ttl"] != float64(900) || perms["cloud.server.read"].(map[string]interface{})["scope"] != float64(20) {
		t.Fatalf("body: %v", body)
	}
	if res := body["resources"].([]interface{})[0].(map[string]interface{}); res["id"] != float64(5) || res["type"] != "vpc" {
		t.Fatalf("resources: %v", body["resources"])
	}
	if got.ID != 7 || got.Audience != "https://x/api/iam/federation/abc" || got.Resources[0].ResourceID != 5 || got.Permissions[0].Scope != 20 {
		t.Fatalf("identity: %+v", got)
	}
}

// Update sends empty grant lists as [] (clearing them), never token_type or subject.
func TestUpdateFederatedIdentityBody(t *testing.T) {
	var raw string
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPut || r.URL.Path != "/iam/federated-identities/7" {
			t.Fatalf("request: %s %s", r.Method, r.URL.Path)
		}
		b, _ := io.ReadAll(r.Body)
		raw = string(b)
		w.Write([]byte(`{"result":"success","code":200,"data":{"id":7}}`))
	})
	if _, err := c.UpdateFederatedIdentity(7, &FederatedIdentityRequest{Name: "ci", TokenType: "google_id_token", Subject: "123", AllowAnyIP: true}); err != nil {
		t.Fatal(err)
	}
	want := `{"name":"ci","description":"","inherit_api_acl":false,"allow_any_ip":true,"role_ids":[],"permissions":[],"acls":[],"resources":[]}`
	if raw != want {
		t.Fatalf("body:\n got %s\nwant %s", raw, want)
	}
}

// A missing identity is not-found.
func TestGetFederatedIdentityNotFound(t *testing.T) {
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnprocessableEntity)
		w.Write([]byte(`{"result":"error","message":"validation_failed","code":422,"fields":{"id":["The federated identity does not exist"]}}`))
	})
	_, err := c.GetFederatedIdentity(99)
	if !IsNotFound(err) {
		t.Fatalf("want not found, got %v", err)
	}
}

// Roles are read across every page.
func TestListIAMRolesPages(t *testing.T) {
	calls := 0
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		calls++
		if r.URL.Path != "/iam/roles" {
			t.Fatalf("path %s", r.URL.Path)
		}
		switch r.URL.Query().Get("page") {
		case "1":
			w.Write([]byte(`{"result":"success","code":200,"data":[{"id":6,"slug":"viewer","name":"Viewer","is_system":true,"is_active":true,"assignable":true}],"meta":{"pages":{"current":1,"last":2}}}`))
		case "2":
			w.Write([]byte(`{"result":"success","code":200,"data":[{"id":22,"slug":"test","name":"test","is_system":false,"is_active":true,"assignable":true}],"meta":{"pages":{"current":2,"last":2}}}`))
		}
	})
	roles, err := c.ListIAMRoles()
	if err != nil {
		t.Fatal(err)
	}
	if calls != 2 || len(roles) != 2 || roles[0].Slug != "viewer" || roles[1].ID != 22 {
		t.Fatalf("roles: %+v (calls %d)", roles, calls)
	}
}
