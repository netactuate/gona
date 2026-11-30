package gona

import (
	"encoding/json"
	"net/http"
	"testing"
)

// ListAPIACLs decodes entries with and without resources.
func TestListAPIACLs(t *testing.T) {
	var gotQuery string
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/account/api-acls" {
			t.Fatalf("unexpected request %s %s", r.Method, r.URL.Path)
		}
		gotQuery = r.URL.Query().Get("sub_user_id")
		w.Write([]byte(`{"result":"success","message":null,"meta":[],"code":200,"data":[
			{"id":11,"type":4,"start_ip":"192.0.2.10","end_ip":"192.0.2.10","bits":32,"mb_id":5,"sub_id":0,
			 "created_at":"2026-11-17 10:00:00","description":"VPC 901 egress","editable":true,
			 "resources":[{"resource_type":"vpc","resource_id":901,"resource_label":"web"},
			              {"resource_type":"nke_cluster","resource_id":587,"resource_label":null}]},
			{"id":12,"type":4,"start_ip":"203.0.113.0","end_ip":"203.0.113.255","bits":24,"mb_id":5,"sub_id":0,
			 "created_at":"2026-11-01 09:00:00","description":null,"editable":false,"resources":[]}
		]}`))
	})

	acls, err := c.ListAPIACLs(nil)
	if err != nil {
		t.Fatalf("ListAPIACLs: %v", err)
	}
	if gotQuery != "" {
		t.Fatalf("sub_user_id sent without being set: %q", gotQuery)
	}
	if len(acls) != 2 {
		t.Fatalf("want 2 entries, got %d", len(acls))
	}
	a := acls[0]
	if a.ID != 11 || a.Bits != 32 || a.StartIP != "192.0.2.10" || !a.Editable || len(a.Resources) != 2 {
		t.Fatalf("first entry: %+v", a)
	}
	if a.Resources[0].ResourceType != "vpc" || a.Resources[0].ResourceID != 901 || a.Resources[0].ResourceLabel != "web" {
		t.Fatalf("vpc resource: %+v", a.Resources[0])
	}
	if a.Resources[1].ResourceID != 587 || a.Resources[1].ResourceLabel != "" {
		t.Fatalf("nke resource: %+v", a.Resources[1])
	}
	if acls[1].ID != 12 || acls[1].Description != "" || len(acls[1].Resources) != 0 {
		t.Fatalf("customer entry: %+v", acls[1])
	}

	sub := 7
	if _, err := c.ListAPIACLs(&sub); err != nil {
		t.Fatalf("ListAPIACLs(sub): %v", err)
	}
	if gotQuery != "7" {
		t.Fatalf("sub_user_id: got %q", gotQuery)
	}
}

func TestCreateAPIACL(t *testing.T) {
	var got map[string]interface{}
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/account/api-acls" {
			t.Fatalf("unexpected request %s %s", r.Method, r.URL.Path)
		}
		if ct := r.Header.Get("Content-Type"); ct != "application/json" {
			t.Fatalf("content type %q", ct)
		}
		json.NewDecoder(r.Body).Decode(&got)
		w.Write([]byte(`{"result":"success","code":200,"data":{"id":21,"start_ip":"198.51.100.0","end_ip":"198.51.100.255","bits":24,"sub_id":0,"description":"office","editable":true,"resources":[]}}`))
	})

	acl, err := c.CreateAPIACL(APIACLRequest{CIDR: "198.51.100.0/24", Description: "office"})
	if err != nil {
		t.Fatalf("CreateAPIACL: %v", err)
	}
	if acl.ID != 21 || acl.SubID != 0 {
		t.Fatalf("entry: %+v", acl)
	}
	if got["cidr"] != "198.51.100.0/24" || got["description"] != "office" {
		t.Fatalf("body: %v", got)
	}
	if _, ok := got["sub_user_id"]; ok {
		t.Fatalf("sub_user_id sent without being set: %v", got)
	}

	zero := 0
	if _, err := c.CreateAPIACL(APIACLRequest{CIDR: "198.51.100.0/24", Description: "office", SubUserID: &zero}); err != nil {
		t.Fatalf("CreateAPIACL: %v", err)
	}
	if v, ok := got["sub_user_id"]; !ok || v != float64(0) {
		t.Fatalf("explicit sub_user_id 0 not sent: %v", got)
	}
}

func TestUpdateAPIACL(t *testing.T) {
	var got map[string]interface{}
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPatch || r.URL.Path != "/account/api-acls" {
			t.Fatalf("unexpected request %s %s", r.Method, r.URL.Path)
		}
		json.NewDecoder(r.Body).Decode(&got)
		w.Write([]byte(`{"result":"success","code":200,"data":{"id":21,"start_ip":"198.51.100.0","bits":25,"sub_id":0,"description":"office 2","resources":[]}}`))
	})

	if _, err := c.UpdateAPIACL(21, "198.51.100.0/25", "office 2"); err != nil {
		t.Fatalf("UpdateAPIACL: %v", err)
	}
	if got["id"] != float64(21) || got["cidr"] != "198.51.100.0/25" || got["description"] != "office 2" {
		t.Fatalf("body: %v", got)
	}
}

func TestDeleteAPIACL(t *testing.T) {
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodDelete || r.URL.Path != "/account/api-acls/21" {
			t.Fatalf("unexpected request %s %s", r.Method, r.URL.Path)
		}
		w.Write([]byte(`{"result":"success","code":200,"data":"ACL has been removed"}`))
	})
	if err := c.DeleteAPIACL(21); err != nil {
		t.Fatalf("DeleteAPIACL: %v", err)
	}
}

func TestDeleteAPIACLKeepsRefusal(t *testing.T) {
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnprocessableEntity)
		w.Write([]byte(`{"result":"error","message":"validation failed","code":422,"fields":{"id":["The id is not an API ACL you may manage"]}}`))
	})
	err := c.DeleteAPIACL(21)
	if err == nil || IsNotFound(err) {
		t.Fatalf("want a plain error, got %v", err)
	}
}

func TestGetAPIACL(t *testing.T) {
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/account/api-acls/21" {
			t.Fatalf("unexpected request %s %s", r.Method, r.URL.Path)
		}
		w.Write([]byte(`{"result":"success","code":200,"data":{"id":21,"type":4,"start_ip":"203.0.113.25","end_ip":"203.0.113.25","bits":32,"sub_id":501,"description":"home","editable":true,"resources":[]}}`))
	})
	acl, err := c.GetAPIACL(21)
	if err != nil {
		t.Fatalf("GetAPIACL: %v", err)
	}
	if acl.ID != 21 || acl.SubID != 501 || acl.Bits != 32 || !acl.Editable {
		t.Fatalf("entry: %+v", acl)
	}
}

func TestGetAPIACLNotVisibleIsNotFound(t *testing.T) {
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnprocessableEntity)
		w.Write([]byte(`{"result":"error","message":"validation failed","code":422,"fields":{"id":["The id is not an API ACL you may view"]}}`))
	})
	if _, err := c.GetAPIACL(21); !IsNotFound(err) {
		t.Fatalf("want not found, got %v", err)
	}
}
