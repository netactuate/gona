package gona

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"testing"
)

func TestDeleteQueryParameters(t *testing.T) {
	for _, headerKey := range []bool{false, true} {
		mode := "query key"
		if headerKey {
			mode = "header key"
		}
		t.Run(mode, func(t *testing.T) {
			for _, tt := range []struct {
				name string
				path string
				want url.Values
				call func(*Client) error
			}{
				{
					name: "cloud unbind",
					path: "/cloud/42/firewall-sets/example",
					want: url.Values{"firewall_set_id": {"example"}},
					call: func(c *Client) error { return c.UnbindCloudFirewallSet(42, "example") },
				},
				{
					name: "BGP group unbind",
					path: "/bgp/bgp-groups/42/firewall-sets/9",
					want: url.Values{"firewall_set_id": {"9"}},
					call: func(c *Client) error { return c.UnbindBGPGroupFirewallSet(42, 9) },
				},
				{
					name: "existing query and encoded values",
					path: "/example",
					want: url.Values{"existing": {"keep"}, "value": {"a & b+/?", "second"}},
					call: func(c *Client) error {
						return c.delete(context.Background(), "example?existing=keep", url.Values{"value": {"a & b+/?", "second"}}, nil)
					},
				},
				{
					name: "nil values",
					path: "/example",
					want: url.Values{},
					call: func(c *Client) error { return c.delete(context.Background(), "example", nil, nil) },
				},
				{
					name: "empty values",
					path: "/example",
					want: url.Values{"existing": {"keep"}},
					call: func(c *Client) error {
						return c.delete(context.Background(), "example?existing=keep", url.Values{}, nil)
					},
				},
			} {
				t.Run(tt.name, func(t *testing.T) {
					want := tt.want
					if !headerKey {
						want.Set("key", "test-key")
					}
					srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
						if r.Method != http.MethodDelete || r.URL.Path != tt.path {
							t.Errorf("request = %s %s, want DELETE %s", r.Method, r.URL.Path, tt.path)
						}
						if got := r.URL.Query(); !reflect.DeepEqual(got, want) {
							t.Errorf("query = %v, want %v", got, want)
						}
						wantHeader := ""
						if headerKey {
							wantHeader = "test-key"
						}
						if got := r.Header.Get(keyHeader); got != wantHeader {
							t.Errorf("key header = %q, want %q", got, wantHeader)
						}
						w.Write([]byte(`{"result":"success","code":200}`))
					}))
					defer srv.Close()
					c := NewClientCustom("test-key", srv.URL+"/")
					c.keyInHeader = headerKey
					if err := tt.call(c); err != nil {
						t.Fatal(err)
					}
				})
			}
		})
	}
}
