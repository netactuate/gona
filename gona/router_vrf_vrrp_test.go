package gona

import (
	"io"
	"net/http"
	"strings"
	"testing"
)

const vrrpGroupsPath = "/cloud-routing/routers/7/config/vrfs/8/vrrp-groups"

const vrrpGroupList = `{"code":200,"data":[
	{"vrrpGroupId":21,"name":"lan-gw","interfaceId":3,"vrid":10,"priority":150,"virtualAddresses":["10.0.0.1/24","2001:db8::1/64"],"preempt":false,"advertiseIntervalSeconds":2,"authentication":"********"},
	{"vrrpGroupId":22,"name":null,"interfaceId":3,"vrid":11,"priority":100,"virtualAddresses":["10.0.0.2/24"],"preempt":true,"advertiseIntervalSeconds":1,"authentication":null}]}`

// Every field is sent; authentication only when set.
func TestRouterVRFVRRPGroupSendsExactBody(t *testing.T) {
	password := "s3cret"
	cases := []struct {
		name   string
		method string
		req    CreateRouterVRFVRRPGroupRequest
		want   string
	}{
		{
			name:   "create without authentication",
			method: http.MethodPost,
			req: CreateRouterVRFVRRPGroupRequest{Name: "lan-gw", InterfaceID: 3, VRID: 10, Priority: 100,
				VirtualAddresses: []string{"10.0.0.1/24"}, Preempt: true, AdvertiseIntervalSeconds: 1},
			want: `{"name":"lan-gw","interfaceId":3,"vrid":10,"priority":100,"virtualAddresses":["10.0.0.1/24"],"preempt":true,"advertiseIntervalSeconds":1}`,
		},
		{
			name:   "update with authentication and preempt off",
			method: http.MethodPut,
			req: CreateRouterVRFVRRPGroupRequest{Name: "lan-gw", InterfaceID: 4, VRID: 12, Priority: 200,
				VirtualAddresses: []string{"10.0.0.1/24", "10.0.0.3/24"}, Preempt: false, AdvertiseIntervalSeconds: 3, Authentication: &password},
			want: `{"name":"lan-gw","interfaceId":4,"vrid":12,"priority":200,"virtualAddresses":["10.0.0.1/24","10.0.0.3/24"],"preempt":false,"advertiseIntervalSeconds":3,"authentication":"s3cret"}`,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var body string
			c := newSDKCoverageTestV3Client(t, func(w http.ResponseWriter, r *http.Request) {
				wantPath := vrrpGroupsPath
				if tc.method == http.MethodPut {
					wantPath += "/21"
				}
				if r.Method != tc.method || r.URL.Path != wantPath {
					t.Fatalf("request = %s %s, want %s %s", r.Method, r.URL.Path, tc.method, wantPath)
				}
				b, _ := io.ReadAll(r.Body)
				body = string(b)
				w.Write([]byte(`{"code":200,"data":{"vrrpGroupId":21}}`))
			})

			if tc.method == http.MethodPost {
				resp, err := c.CreateRouterVRFVRRPGroup(7, 8, tc.req)
				if err != nil {
					t.Fatal(err)
				}
				if resp.VRRPGroupID != 21 {
					t.Errorf("vrrpGroupId = %d, want 21", resp.VRRPGroupID)
				}
			} else if err := c.UpdateRouterVRFVRRPGroup(7, 8, 21, tc.req); err != nil {
				t.Fatal(err)
			}
			if body != tc.want {
				t.Errorf("body = %s\nwant   %s", body, tc.want)
			}
		})
	}
}

func TestGetRouterVRFVRRPGroupDecodesList(t *testing.T) {
	c := newSDKCoverageTestV3Client(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != vrrpGroupsPath {
			t.Fatalf("request = %s %s, want GET %s (the list, never the single GET)", r.Method, r.URL.Path, vrrpGroupsPath)
		}
		w.Write([]byte(vrrpGroupList))
	})

	g, err := c.GetRouterVRFVRRPGroup(7, 8, 21)
	if err != nil {
		t.Fatal(err)
	}
	if g.Name == nil || *g.Name != "lan-gw" || g.InterfaceID != 3 || g.VRID != 10 || g.Priority != 150 || g.Preempt ||
		g.AdvertiseIntervalSeconds != 2 || g.Authentication == nil || *g.Authentication != "********" ||
		strings.Join(g.VirtualAddresses, ",") != "10.0.0.1/24,2001:db8::1/64" {
		t.Errorf("group 21 = %+v", g)
	}

	g, err = c.GetRouterVRFVRRPGroup(7, 8, 22)
	if err != nil {
		t.Fatal(err)
	}
	if g.Name != nil || g.Authentication != nil || !g.Preempt || g.Priority != 100 {
		t.Errorf("group 22 = %+v", g)
	}
}

// Missing groups, routers and VRFs are not-found; a 500 is not.
func TestGetRouterVRFVRRPGroupNotFound(t *testing.T) {
	missing := newSDKCoverageTestV3Client(t, func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"code":200,"data":[]}`))
	})
	if _, err := missing.GetRouterVRFVRRPGroup(7, 8, 21); !IsV3NotFound(err) {
		t.Errorf("missing group: err = %v, want V3NotFoundError", err)
	}

	for _, tc := range []struct {
		code int
		body string
	}{
		{404, `{"code":404,"message":"The cloud router does not exist."}`},
		{404, `{"code":404,"message":"This VRF does not exist."}`},
		{400, `{"code":400,"message":"Your request is not valid.","errors":["This VRF does not exist."]}`},
	} {
		c := newSDKCoverageTestV3Client(t, func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(tc.code)
			w.Write([]byte(tc.body))
		})
		if _, err := c.GetRouterVRFVRRPGroup(7, 8, 21); !IsV3NotFound(err) {
			t.Errorf("%d %s: err = %v, want V3NotFoundError", tc.code, tc.body, err)
		}
	}

	c := newSDKCoverageTestV3Client(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(500)
		w.Write([]byte(`{"code":500,"message":"An error occurred while processing your request."}`))
	})
	if _, err := c.GetRouterVRFVRRPGroup(7, 8, 21); err == nil || IsV3NotFound(err) {
		t.Errorf("500: err = %v, want an error that is not not-found", err)
	}
}

func TestDeleteRouterVRFVRRPGroup(t *testing.T) {
	var path string
	c := newSDKCoverageTestV3Client(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodDelete {
			t.Fatalf("method = %s, want DELETE", r.Method)
		}
		path = r.URL.Path
		w.Write([]byte(`{"code":200,"data":{"vrrpGroupId":21}}`))
	})
	if err := c.DeleteRouterVRFVRRPGroup(7, 8, 21); err != nil {
		t.Fatal(err)
	}
	if path != vrrpGroupsPath+"/21" {
		t.Errorf("path = %s, want %s/21", path, vrrpGroupsPath)
	}

	refused := newSDKCoverageTestV3Client(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(400)
		w.Write([]byte(`{"code":400,"message":"Your request is not valid.","errors":["Commit failed."]}`))
	})
	if err := refused.DeleteRouterVRFVRRPGroup(7, 8, 21); err == nil || IsV3NotFound(err) {
		t.Errorf("refused delete: err = %v, want an error that is not not-found", err)
	}
}
