package gona

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"reflect"
	"testing"
)

func gatewayRoutesTestClient(t *testing.T) (*V3Client, *int) {
	t.Helper()
	calls := 0
	c := newSDKCoverageTestV3Client(t, func(w http.ResponseWriter, r *http.Request) {
		calls++
		if r.Method != "GET" || r.URL.Path != "/vpcs/12/gateway/routes" {
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL)
		}
		switch r.URL.Query().Get("offset") {
		case "":
			fmt.Fprint(w, `{"code":200,"data":{"meta":{"total":3,"offset":0,"limit":2},"data":[{"rowId":"static:7","routeId":7,"kind":"static","attachmentId":null,"destination":"192.0.2.0/24","nextHops":["10.0.0.1"],"description":"used when the primary is not found","source":"static","systemSource":null,"state":"applied","failureReason":null,"timestamps":{"createdOn":"2026-12-01","firstAppliedOn":"2026-12-02"}},{"rowId":"attachment:8","routeId":null,"kind":"attachment","attachmentId":8,"description":null,"source":{"attachmentId":8},"systemSource":{"type":"attachment"},"state":"pending","timestamps":null}]}}`)
		case "2":
			if r.URL.Query().Get("limit") != "2" {
				t.Fatalf("query: %s", r.URL.RawQuery)
			}
			fmt.Fprint(w, `{"code":200,"data":{"meta":{"total":3,"offset":2,"limit":2},"data":[{"rowId":"system:default","routeId":null,"kind":"system","description":null,"source":null}]}}`)
		default:
			t.Fatalf("unexpected offset: %s", r.URL.RawQuery)
		}
	})
	return c, &calls
}

func TestListVPCGatewayRoutes(t *testing.T) {
	c, calls := gatewayRoutesTestClient(t)
	routes, err := c.ListVPCGatewayRoutes(12)
	if err != nil {
		t.Fatal(err)
	}
	if *calls != 2 || len(routes) != 3 {
		t.Fatalf("calls=%d routes=%+v", *calls, routes)
	}
	r := routes[0]
	if r.RowID != "static:7" || r.RouteID != 7 || r.Kind != VPCGatewayRouteKindStatic || r.Destination != "192.0.2.0/24" || !reflect.DeepEqual(r.NextHops, []string{"10.0.0.1"}) || r.Description != "used when the primary is not found" || string(r.Source) != `"static"` || r.State != VPCGatewayRouteStateApplied || r.FailureReason != "" || r.Timestamps.CreatedOn != "2026-12-01" || r.Timestamps.FirstAppliedOn != "2026-12-02" {
		t.Fatalf("static row: %+v", r)
	}
	if r := routes[1]; r.Kind != VPCGatewayRouteKindAttachment || r.AttachmentID != 8 || r.RouteID != 0 || r.Description != "" || string(r.Source) != `{"attachmentId":8}` || string(r.SystemSource) != `{"type":"attachment"}` || r.Timestamps.CreatedOn != "" {
		t.Fatalf("attachment row: %+v", r)
	}
	if r := routes[2]; r.Kind != VPCGatewayRouteKindSystem || r.RouteID != 0 || r.Description != "" || r.NextHops != nil {
		t.Fatalf("system row: %+v", r)
	}
}

func TestGetVPCGatewayRoute(t *testing.T) {
	for _, id := range []int{7, 99, 0, -1} {
		t.Run(fmt.Sprint(id), func(t *testing.T) {
			c, calls := gatewayRoutesTestClient(t)
			route, err := c.GetVPCGatewayRoute(12, id)
			if *calls != 2 {
				t.Fatalf("calls=%d", *calls)
			}
			if id == 7 {
				if err != nil || route == nil || route.RouteID != id {
					t.Fatalf("route=%+v err=%v", route, err)
				}
				return
			}
			var missing *V3NotFoundError
			if route != nil || !errors.As(err, &missing) || missing.StatusCode != 404 {
				t.Fatalf("route=%+v err=%v", route, err)
			}
		})
	}
}

func TestCreateVPCGatewayRoute(t *testing.T) {
	for _, description := range []string{"", "backup"} {
		for _, response := range []string{`{"routeId":7}`, `{}`, `{"routeId":0}`, `{"routeId":-1}`} {
			t.Run(description+response, func(t *testing.T) {
				req := &CreateVPCGatewayRouteRequest{Network: "192.0.2.0/24", NextHop: "10.0.0.1", Description: description}
				before := *req
				c := newSDKCoverageTestV3Client(t, func(w http.ResponseWriter, r *http.Request) {
					if r.Method != "POST" || r.URL.Path != "/vpcs/12/gateway/routes" {
						t.Fatalf("request: %s %s", r.Method, r.URL)
					}
					var body map[string]interface{}
					if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
						t.Fatal(err)
					}
					want := map[string]interface{}{"ipVersion": float64(4), "network": "192.0.2.0/24", "nextHop": "10.0.0.1"}
					if description != "" {
						want["description"] = description
					}
					if !reflect.DeepEqual(body, want) {
						t.Fatalf("body=%v want=%v", body, want)
					}
					fmt.Fprintf(w, `{"code":200,"data":%s}`, response)
				})
				id, err := c.CreateVPCGatewayRoute(12, req)
				if response == `{"routeId":7}` {
					if err != nil || id != 7 {
						t.Fatalf("id=%d err=%v", id, err)
					}
				} else if err == nil || id != 0 {
					t.Fatalf("id=%d err=%v", id, err)
				}
				if *req != before {
					t.Fatalf("request modified: %+v", req)
				}
			})
		}
	}
}

func TestUpdateVPCGatewayRoute(t *testing.T) {
	description := "backup"
	for _, desc := range []*string{nil, &description} {
		c := newSDKCoverageTestV3Client(t, func(w http.ResponseWriter, r *http.Request) {
			if r.Method != "PATCH" || r.URL.Path != "/vpcs/12/gateway/routes/7" {
				t.Fatalf("request: %s %s", r.Method, r.URL)
			}
			body, err := io.ReadAll(r.Body)
			if err != nil {
				t.Fatal(err)
			}
			want := `{"nextHop":"10.0.0.2","description":null}`
			if desc != nil {
				want = `{"nextHop":"10.0.0.2","description":"backup"}`
			}
			if string(body) != want {
				t.Fatalf("body=%s want=%s", body, want)
			}
			fmt.Fprint(w, `{"code":200,"data":{}}`)
		})
		if err := c.UpdateVPCGatewayRoute(12, 7, &UpdateVPCGatewayRouteRequest{NextHop: "10.0.0.2", Description: desc}); err != nil {
			t.Fatal(err)
		}
	}
}

func TestDeleteVPCGatewayRoute(t *testing.T) {
	for _, status := range []int{204, 400} {
		c := newSDKCoverageTestV3Client(t, func(w http.ResponseWriter, r *http.Request) {
			if r.Method != "DELETE" || r.URL.Path != "/vpcs/12/gateway/routes/7" {
				t.Fatalf("request: %s %s", r.Method, r.URL)
			}
			w.WriteHeader(status)
			if status == 400 {
				fmt.Fprint(w, `{"code":400,"message":"The route does not exist in this VPC."}`)
			}
		})
		err := c.DeleteVPCGatewayRoute(12, 7)
		if status == 204 {
			if err != nil {
				t.Fatal(err)
			}
		} else if !IsV3NotFound(err) {
			t.Fatalf("expected not-found: %v", err)
		}
	}
}

func TestV3SemanticNotFoundEnvelope(t *testing.T) {
	cases := []struct {
		name          string
		method        string
		status        int
		body          string
		missing, fail bool
	}{
		{"list envelope", "GET", 200, `{"code":200,"data":{"data":[{"description":"not found"}]}}`, false, false},
		{"zero code", "GET", 200, `{"code":0,"data":{"data":[{"description":"does not exist"}]}}`, false, false},
		{"other success", "GET", 201, `{"code":201,"data":{"data":[{"description":"not found"}]}}`, false, false},
		{"empty list", "GET", 200, `{"data":{"data":[]},"message":"not found"}`, false, false},
		{"single object", "GET", 200, `{"code":200,"data":{"description":"not found"}}`, true, true},
		{"post list", "POST", 200, `{"code":200,"data":{"data":[{"description":"not found"}]}}`, true, true},
		{"scalar data", "GET", 200, `{"code":200,"data":"not found"}`, true, true},
		{"bare array", "GET", 200, `{"data":[],"message":"not found"}`, true, true},
		{"false data", "GET", 200, `{"data":false,"message":"not found"}`, true, true},
		{"missing", "GET", 404, `{"code":200,"data":{"data":[]}}`, true, true},
		{"gone", "GET", 410, `{}`, true, true},
		{"bad request", "GET", 400, `{"code":200,"data":{"data":[]},"message":"does not exist"}`, true, true},
		{"server error", "GET", 500, `{"message":"not found"}`, true, true},
		{"body error", "GET", 200, `{"code":400,"data":{"data":[]},"message":"not found"}`, true, true},
		{"no data", "GET", 200, `{"code":200,"message":"not found"}`, true, true},
		{"null data", "GET", 200, `{"code":200,"data":null,"message":"does not exist"}`, true, true},
		{"null list", "GET", 200, `{"code":200,"data":{"data":null},"message":"not found"}`, true, true},
		{"object list", "GET", 200, `{"code":200,"data":{"data":{}},"message":"not found"}`, true, true},
		{"malformed", "GET", 200, `not found`, true, true},
		{"ordinary error", "GET", 400, `{"message":"invalid request"}`, false, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c := newSDKCoverageTestV3Client(t, func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(tc.status); fmt.Fprint(w, tc.body) })
			_, err := c.doRequest(tc.method, "/vpcs/12/gateway/routes", nil)
			if (err != nil) != tc.fail || IsV3NotFound(err) != tc.missing {
				t.Fatalf("err=%v missing=%v; want fail=%v missing=%v", err, IsV3NotFound(err), tc.fail, tc.missing)
			}
		})
	}
}
