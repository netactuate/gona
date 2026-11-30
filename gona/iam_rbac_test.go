package gona

import (
	"encoding/json"
	"io"
	"net/http"
	"testing"
)

func TestGetIAMRole(t *testing.T) {
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/iam/roles/42" {
			t.Fatalf("unexpected request %s %s", r.Method, r.URL.Path)
		}
		w.Write([]byte(`{"result":"success","code":200,"data":{"id":42,"slug":"net-ops","name":"Net Ops","description":null,
			"is_system":false,"is_active":true,"members":0,"session_idle_timeout":null,"session_max_duration":60,
			"permissions":{"cloud.vpc.manage":{"scope":20,"use":true,"delegate":false,"inherited":false},
			               "tag.read":{"scope":20,"use":true,"delegate":false,"inherited":false}},
			"parent":{"id":3,"slug":"blank","name":"Blank"}}}`))
	})
	role, err := c.GetIAMRole(42)
	if err != nil {
		t.Fatalf("GetIAMRole: %v", err)
	}
	if role.Slug != "net-ops" || role.Parent == nil || role.Parent.Slug != "blank" || len(role.Permissions) != 2 ||
		role.Permissions["cloud.vpc.manage"].Scope != IAMScopeAccount || role.SessionIdleTimeout != nil ||
		role.SessionMaxDuration == nil || *role.SessionMaxDuration != 60 {
		t.Fatalf("role: %+v", role)
	}
}

func TestGetIAMRoleEmptyPermissions(t *testing.T) {
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"result":"success","code":200,"data":{"id":3,"slug":"blank","is_system":true,"permissions":[],"parent":null}}`))
	})
	role, err := c.GetIAMRole(3)
	if err != nil || role.Permissions == nil || len(role.Permissions) != 0 || role.Parent != nil {
		t.Fatalf("role %+v, err %v", role, err)
	}
}

func TestCreateAndUpdateIAMRole(t *testing.T) {
	var bodies []map[string]interface{}
	var methods []string
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		var b map[string]interface{}
		json.NewDecoder(r.Body).Decode(&b)
		bodies = append(bodies, b)
		methods = append(methods, r.Method+" "+r.URL.Path)
		w.Write([]byte(`{"result":"success","code":200,"data":{"id":42,"slug":"net-ops","permissions":[]}}`))
	})
	scope := IAMScopeOwn
	req := &IAMRoleRequest{Slug: "net-ops", Name: "Net Ops", ParentRoleID: 3,
		Permissions: map[string]IAMRolePermissionOverride{"account.api-acl.manage": {Scope: &scope, Use: true}}}
	if _, err := c.CreateIAMRole(req); err != nil {
		t.Fatalf("CreateIAMRole: %v", err)
	}
	if _, err := c.UpdateIAMRole(42, req); err != nil {
		t.Fatalf("UpdateIAMRole: %v", err)
	}
	if methods[0] != "POST /iam/roles" || methods[1] != "PUT /iam/roles/42" {
		t.Fatalf("requests: %v", methods)
	}
	if bodies[0]["slug"] != "net-ops" || bodies[0]["parent_role_id"] != float64(3) {
		t.Fatalf("create body: %v", bodies[0])
	}
	if _, ok := bodies[1]["slug"]; ok {
		t.Fatalf("update sent slug: %v", bodies[1])
	}
	if _, ok := bodies[1]["parent_role_id"]; ok {
		t.Fatalf("update sent parent: %v", bodies[1])
	}
	perm := bodies[1]["permissions"].(map[string]interface{})["account.api-acl.manage"].(map[string]interface{})
	if perm["scope"] != float64(10) || perm["use"] != true || perm["delegate"] != false {
		t.Fatalf("permission row: %v", perm)
	}
	if req.Slug != "net-ops" {
		t.Fatal("update changed the caller's request")
	}
}

func TestIAMRoleNotFound(t *testing.T) {
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnprocessableEntity)
		w.Write([]byte(`{"result":"error","message":"validation_failed","code":422,"fields":{"id":["The selected role does not exist or is not a custom role of this account"]}}`))
	})
	if err := c.DeleteIAMRole(42); err == nil {
		t.Fatal("want an error")
	}
}

func TestIAMRoleDeleteRefusedWithoutFields(t *testing.T) {
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnprocessableEntity)
		w.Write([]byte(`{"result":"error","message":"Role has holders, unassign or deactivate it first","data":null,"code":422}`))
	})
	if err := c.DeleteIAMRole(42); err == nil || IsNotFound(err) {
		t.Fatalf("want a plain error, got %v", err)
	}
}

func TestGetIAMPrincipal(t *testing.T) {
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/iam/principals/501" {
			t.Fatalf("path %s", r.URL.Path)
		}
		w.Write([]byte(`{"result":"success","code":200,"data":{"sub_id":501,
			"roles":[{"id":5,"slug":"viewer","name":"Viewer","is_system":true,"expires_at":null,"source":"backfill"}],
			"permissions":[{"key":"account.api-acl.manage","scope":20,"use":true,"delegate":false,"expires_at":null,
			  "sources":[{"source":"direct","reference":null,"expires_at":null,"use":true,"delegate":false}],"label":"x","group":"account","risk":"high"}]}}`))
	})
	p, err := c.GetIAMPrincipal(501)
	if err != nil {
		t.Fatalf("GetIAMPrincipal: %v", err)
	}
	if p.SubID != 501 || len(p.Roles) != 1 || p.Roles[0].Slug != "viewer" || len(p.Permissions) != 1 ||
		p.Permissions[0].Sources[0].Source != "direct" {
		t.Fatalf("principal: %+v", p)
	}
}

func TestListIAMPrincipals(t *testing.T) {
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("page") == "1" {
			w.Write([]byte(`{"result":"success","code":200,"data":[{"sub_id":1,"email":"a@example.com"}],"meta":{"pages":{"last":2}}}`))
			return
		}
		w.Write([]byte(`{"result":"success","code":200,"data":[{"sub_id":2,"email":"b@example.com"}],"meta":{"pages":{"last":2}}}`))
	})
	ps, err := c.ListIAMPrincipals()
	if err != nil || len(ps) != 2 || ps[1].Email != "b@example.com" {
		t.Fatalf("principals %+v, err %v", ps, err)
	}
}

func TestAssignAndUnassignIAMRole(t *testing.T) {
	var got []string
	var body map[string]interface{}
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		got = append(got, r.Method+" "+r.URL.Path)
		if r.Method == http.MethodPost {
			json.NewDecoder(r.Body).Decode(&body)
		}
		w.Write([]byte(`{"result":"success","code":200,"data":[]}`))
	})
	if err := c.AssignIAMRole(501, 42, nil); err != nil {
		t.Fatalf("AssignIAMRole: %v", err)
	}
	if err := c.UnassignIAMRole(501, 42); err != nil {
		t.Fatalf("UnassignIAMRole: %v", err)
	}
	if got[0] != "POST /iam/assignments" || got[1] != "DELETE /iam/assignments/501/42" ||
		body["sub_id"] != float64(501) || body["role_id"] != float64(42) {
		t.Fatalf("requests %v body %v", got, body)
	}
}

func TestGrantAndRevokeIAMPermissions(t *testing.T) {
	var got []string
	var bodies []map[string]interface{}
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		got = append(got, r.Method+" "+r.URL.Path)
		b, _ := io.ReadAll(r.Body)
		var m map[string]interface{}
		json.Unmarshal(b, &m)
		bodies = append(bodies, m)
		w.Write([]byte(`{"result":"success","code":200,"data":[]}`))
	})
	if err := c.GrantIAMPermissions(501, []IAMPermissionGrant{{PermissionKey: "cloud.vpc.read", Scope: IAMScopeAccount, Use: true}}); err != nil {
		t.Fatalf("GrantIAMPermissions: %v", err)
	}
	if err := c.RevokeIAMPermissions(501, []string{"cloud.vpc.read"}); err != nil {
		t.Fatalf("RevokeIAMPermissions: %v", err)
	}
	if got[0] != "POST /iam/grants" || got[1] != "DELETE /iam/grants/501" {
		t.Fatalf("requests %v", got)
	}
	perm := bodies[0]["permissions"].([]interface{})[0].(map[string]interface{})
	if perm["permission_key"] != "cloud.vpc.read" || perm["scope"] != float64(20) || perm["use"] != true || perm["delegate"] != false {
		t.Fatalf("grant body %v", bodies[0])
	}
	keys := bodies[1]["permission_keys"].([]interface{})
	if len(keys) != 1 || keys[0] != "cloud.vpc.read" {
		t.Fatalf("revoke body %v", bodies[1])
	}
}

func TestGetIAMPermissionCatalog(t *testing.T) {
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"result":"success","code":200,"data":{"groups":{
			"cloud":[{"key":"cloud.vpc.read","label":"Read VPCs","description":null,"risk":"low","scopes":["account"],"owner_only":false,"blessed":true}],
			"account":[{"key":"account.api-acl.manage","label":"Manage API ACLs","risk":"high","scopes":["own","account"],"owner_only":false,"blessed":true}]},
			"baseline":["tag.read"],"grantable":{"cloud.vpc.read":20}}}`))
	})
	cat, err := c.GetIAMPermissionCatalog()
	if err != nil {
		t.Fatalf("GetIAMPermissionCatalog: %v", err)
	}
	if len(cat.Permissions) != 2 || cat.Permissions[0].Key != "account.api-acl.manage" || cat.Permissions[0].Group != "account" ||
		len(cat.Permissions[0].Scopes) != 2 || len(cat.Baseline) != 1 {
		t.Fatalf("catalog %+v", cat)
	}
}

func TestIAMExpiresAtSent(t *testing.T) {
	var bodies []map[string]interface{}
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		var b map[string]interface{}
		json.NewDecoder(r.Body).Decode(&b)
		bodies = append(bodies, b)
		w.Write([]byte(`{"result":"success","code":200,"data":[]}`))
	})
	at := "2027-01-31T00:00:00Z"
	if err := c.AssignIAMRole(1, 2, &at); err != nil {
		t.Fatal(err)
	}
	if err := c.GrantIAMPermissions(1, []IAMPermissionGrant{{PermissionKey: "dns.read", Scope: IAMScopeAccount, Use: true, ExpiresAt: &at}}); err != nil {
		t.Fatal(err)
	}
	if err := c.AssignIAMRole(1, 2, nil); err != nil {
		t.Fatal(err)
	}
	if bodies[0]["expires_at"] != at || bodies[1]["permissions"].([]interface{})[0].(map[string]interface{})["expires_at"] != at {
		t.Fatalf("expires_at not sent: %v", bodies[:2])
	}
	if v, ok := bodies[2]["expires_at"]; !ok || v != nil {
		t.Fatalf("cleared expires_at must be sent as null: %v", bodies[2])
	}
}
