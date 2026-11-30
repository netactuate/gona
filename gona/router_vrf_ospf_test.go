package gona

import (
	"encoding/json"
	"io"
	"net/http"
	"testing"
)

const ospfPath = "/cloud-routing/routers/7/config/vrfs/8/ospf"

func ospfIntPtr(v int) *int { return &v }

func ospfStringPtr(v string) *string { return &v }

// The OSPF PUT body.
func TestUpdateRouterVRFOSPFSendsExactBody(t *testing.T) {
	cases := []struct {
		name string
		req  UpdateRouterVRFOSPFRequest
		want string
	}{
		{
			name: "interface mode",
			req: UpdateRouterVRFOSPFRequest{
				Enabled: true,
				Areas:   []RouterVRFOSPFArea{{AreaID: "0"}, {AreaID: "0.0.0.1"}},
				Interfaces: []RouterVRFOSPFInterface{
					{Area: "0", Type: "point-to-point", Cost: 10, Hello: 10, Dead: 40, InterfaceID: ospfIntPtr(12)},
					{Area: "0.0.0.1", Type: "broadcast", Cost: 5, Hello: 2, Dead: 8, Passive: true, TunnelID: ospfIntPtr(3)},
				},
			},
			want: `{"enabled":true,"areas":[{"areaId":0,"networks":[]},{"areaId":"0.0.0.1","networks":[]}],"interfaces":[{"area":0,"type":"point-to-point","cost":10,"hello":10,"dead":40,"passive":false,"interfaceId":12},{"area":"0.0.0.1","type":"broadcast","cost":5,"hello":2,"dead":8,"passive":true,"tunnelId":3}]}`,
		},
		{
			name: "network mode with router id",
			req: UpdateRouterVRFOSPFRequest{
				Enabled:      true,
				OSPFRouterID: ospfStringPtr("192.0.2.1"),
				Areas:        []RouterVRFOSPFArea{{AreaID: "4294967295", Networks: []RouterVRFOSPFNetwork{{Network: "10.0.0.0/24"}}}},
			},
			want: `{"enabled":true,"ospfRouterId":"192.0.2.1","areas":[{"areaId":4294967295,"networks":[{"network":"10.0.0.0/24"}]}],"interfaces":[]}`,
		},
		{
			name: "no areas",
			req:  UpdateRouterVRFOSPFRequest{Enabled: true},
			want: `{"enabled":true,"areas":[],"interfaces":[]}`,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var body string
			c := newSDKCoverageTestV3Client(t, func(w http.ResponseWriter, r *http.Request) {
				if r.Method != http.MethodPut || r.URL.Path != ospfPath {
					t.Fatalf("request = %s %s, want PUT %s", r.Method, r.URL.Path, ospfPath)
				}
				b, _ := io.ReadAll(r.Body)
				body = string(b)
				w.Write([]byte(`{"code":200}`))
			})

			if err := c.UpdateRouterVRFOSPF(7, 8, tc.req); err != nil {
				t.Fatal(err)
			}
			if body != tc.want {
				t.Errorf("body = %s\nwant   %s", body, tc.want)
			}
		})
	}
}

// UpdateRouterVRFOSPF doesn't modify the caller's request.
func TestUpdateRouterVRFOSPFLeavesRequestAlone(t *testing.T) {
	c := newSDKCoverageTestV3Client(t, func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"code":200}`))
	})
	req := UpdateRouterVRFOSPFRequest{Enabled: true, Areas: []RouterVRFOSPFArea{{AreaID: "0"}}}
	if err := c.UpdateRouterVRFOSPF(7, 8, req); err != nil {
		t.Fatal(err)
	}
	if req.Areas[0].Networks != nil || req.Interfaces != nil {
		t.Errorf("request changed: %+v", req)
	}
}

// Only a canonical decimal area ID is sent as a number.
func TestRouterVRFOSPFAreaIDMarshal(t *testing.T) {
	for in, want := range map[RouterVRFOSPFAreaID]string{
		"0":                    `0`,
		"1":                    `1`,
		"4294967295":           `4294967295`,
		"0.0.0.0":              `"0.0.0.0"`,
		"01":                   `"01"`,
		"":                     `""`,
		"-1":                   `"-1"`,
		"99999999999999999999": `"99999999999999999999"`,
	} {
		got, err := json.Marshal(in)
		if err != nil {
			t.Fatalf("%q: %v", in, err)
		}
		if string(got) != want {
			t.Errorf("%q marshals to %s, want %s", in, got, want)
		}
	}
}

func TestGetRouterVRFOSPFDecodesStoredDocument(t *testing.T) {
	c := newSDKCoverageTestV3Client(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != ospfPath {
			t.Fatalf("request = %s %s, want GET %s", r.Method, r.URL.Path, ospfPath)
		}
		w.Write([]byte(`{"code":200,"data":{"enabled":true,"ospfRouterId":"192.0.2.1","areas":[
			{"areaId":0,"networks":[{"network":{"cidr":"10.0.0.0/24","addr":"10.0.0.0","prefix":24}},{"network":"10.1.0.0/16","name":"n","description":"d"}]},
			{"areaId":"0.0.0.1","networks":[]}],
			"interfaces":[{"area":"0.0.0.1","type":"broadcast","cost":10,"hello":10,"dead":40,"passive":true,"tunnelId":3}]}}`))
	})

	ospf, err := c.GetRouterVRFOSPF(7, 8)
	if err != nil {
		t.Fatal(err)
	}
	if !ospf.Enabled || ospf.OSPFRouterID == nil || *ospf.OSPFRouterID != "192.0.2.1" {
		t.Errorf("ospf = %+v", ospf)
	}
	if len(ospf.Areas) != 2 || ospf.Areas[0].AreaID != "0" || ospf.Areas[1].AreaID != "0.0.0.1" {
		t.Fatalf("areas = %+v", ospf.Areas)
	}
	nets := ospf.Areas[0].Networks
	if len(nets) != 2 || nets[0].Network != "10.0.0.0/24" || nets[1].Network != "10.1.0.0/16" {
		t.Errorf("networks = %+v", nets)
	}
	if nets[1].Name == nil || *nets[1].Name != "n" {
		t.Errorf("network name = %v, want n", nets[1].Name)
	}
	if len(ospf.Interfaces) != 1 {
		t.Fatalf("interfaces = %+v", ospf.Interfaces)
	}
	i := ospf.Interfaces[0]
	if i.Area != "0.0.0.1" || i.Type != "broadcast" || i.Cost != 10 || i.Hello != 10 || i.Dead != 40 || !i.Passive || i.InterfaceID != nil || i.TunnelID == nil || *i.TunnelID != 3 {
		t.Errorf("interface = %+v", i)
	}
}

func TestGetRouterVRFOSPFEmptyDefault(t *testing.T) {
	c := newSDKCoverageTestV3Client(t, func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"code":200,"data":{"enabled":false,"areas":[],"interfaces":[]}}`))
	})

	ospf, err := c.GetRouterVRFOSPF(7, 8)
	if err != nil {
		t.Fatal(err)
	}
	if ospf.Enabled || ospf.OSPFRouterID != nil || len(ospf.Areas) != 0 || len(ospf.Interfaces) != 0 {
		t.Errorf("ospf = %+v, want the empty default", ospf)
	}
}

func TestGetRouterVRFOSPFRejectsBadShapes(t *testing.T) {
	for _, body := range []string{
		`{"code":200,"data":{"enabled":true,"areas":[{"areaId":true,"networks":[]}],"interfaces":[]}}`,
		`{"code":200,"data":{"enabled":true,"areas":[{"areaId":0,"networks":[{"network":7}]}],"interfaces":[]}}`,
	} {
		c := newSDKCoverageTestV3Client(t, func(w http.ResponseWriter, r *http.Request) {
			w.Write([]byte(body))
		})
		if _, err := c.GetRouterVRFOSPF(7, 8); err == nil {
			t.Errorf("%s: want a decode error", body)
		}
	}
}

// A missing router or VRF is not-found.
func TestGetRouterVRFOSPFNotFound(t *testing.T) {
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
		if _, err := c.GetRouterVRFOSPF(7, 8); !IsV3NotFound(err) {
			t.Errorf("%d: err = %v, want V3NotFoundError", tc.code, err)
		}
	}

	c := newSDKCoverageTestV3Client(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(500)
		w.Write([]byte(`{"code":500,"message":"An error occurred while processing your request."}`))
	})
	if _, err := c.GetRouterVRFOSPF(7, 8); err == nil || IsV3NotFound(err) {
		t.Errorf("500: err = %v, want an error that is not not-found", err)
	}
}

func TestDeleteRouterVRFOSPFPathAndNotFound(t *testing.T) {
	var calls int
	c := newSDKCoverageTestV3Client(t, func(w http.ResponseWriter, r *http.Request) {
		calls++
		if r.Method != http.MethodDelete || r.URL.Path != ospfPath {
			t.Fatalf("request = %s %s, want DELETE %s", r.Method, r.URL.Path, ospfPath)
		}
		if calls == 1 {
			w.Write([]byte(`{"code":200}`))
			return
		}
		w.WriteHeader(404)
		w.Write([]byte(`{"code":404,"message":"The cloud router does not exist."}`))
	})

	if err := c.DeleteRouterVRFOSPF(7, 8); err != nil {
		t.Fatal(err)
	}
	if err := c.DeleteRouterVRFOSPF(7, 8); !IsV3NotFound(err) {
		t.Fatalf("err = %v, want V3NotFoundError", err)
	}
}
