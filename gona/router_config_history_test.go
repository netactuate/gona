package gona

import (
	"encoding/json"
	"io"
	"net/http"
	"testing"
)

const configVersionsPath = "/cloud-routing/routers/7/config-versions"

// limit, before and against are sent only when set.
func TestRouterConfigHistoryPathsAndQuery(t *testing.T) {
	cases := []struct {
		name      string
		wantPath  string
		wantQuery string
		body      string
		call      func(c *V3Client) error
	}{
		{"list without paging", configVersionsPath, "", `[]`, func(c *V3Client) error {
			_, err := c.ListRouterConfigVersions(7, 0, 0)
			return err
		}},
		{"list with limit", configVersionsPath, "limit=200", `[]`, func(c *V3Client) error {
			_, err := c.ListRouterConfigVersions(7, 200, 0)
			return err
		}},
		{"list with limit and before", configVersionsPath, "before=12&limit=5", `[]`, func(c *V3Client) error {
			_, err := c.ListRouterConfigVersions(7, 5, 12)
			return err
		}},
		{"detail", configVersionsPath + "/3", "", `{"version":3}`, func(c *V3Client) error {
			_, err := c.GetRouterConfigVersion(7, 3)
			return err
		}},
		{"diff against previous", configVersionsPath + "/3/diff", "", `[]`, func(c *V3Client) error {
			_, err := c.GetRouterConfigVersionDiff(7, 3, 0)
			return err
		}},
		{"diff against 1", configVersionsPath + "/3/diff", "against=1", `[]`, func(c *V3Client) error {
			_, err := c.GetRouterConfigVersionDiff(7, 3, 1)
			return err
		}},
		{"restore preview", configVersionsPath + "/3/restore", "", `{"version":3}`, func(c *V3Client) error {
			_, err := c.PreviewRouterConfigRestore(7, 3)
			return err
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c := newSDKCoverageTestV3Client(t, func(w http.ResponseWriter, r *http.Request) {
				if r.Method != http.MethodGet {
					t.Errorf("method = %s, want GET", r.Method)
				}
				if r.URL.Path != tc.wantPath {
					t.Errorf("path = %s, want %s", r.URL.Path, tc.wantPath)
				}
				q := r.URL.Query()
				if q.Get("key") != "test-key" {
					t.Errorf("key = %q, want test-key", q.Get("key"))
				}
				q.Del("key")
				if got := q.Encode(); got != tc.wantQuery {
					t.Errorf("query = %q, want %q", got, tc.wantQuery)
				}
				w.WriteHeader(http.StatusOK)
				w.Write([]byte(`{"code":200,"data":` + tc.body + `}`))
			})
			if err := tc.call(c); err != nil {
				t.Fatalf("err = %v", err)
			}
		})
	}
}

func TestRouterConfigHistoryDecodes(t *testing.T) {
	c := newSDKCoverageTestV3Client(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		switch r.URL.Path {
		case configVersionsPath:
			w.Write([]byte(`{"code":200,"data":[
				{"version":5,"createdOn":"2026-11-13T10:00:00.000Z","summary":"Interface 4 created"},
				{"version":4,"createdOn":"2026-11-13T09:00:00.000Z","summary":"Router 7 updated"}]}`))
		case configVersionsPath + "/5":
			w.Write([]byte(`{"code":200,"data":{"version":5,"createdOn":"2026-11-13T10:00:00.000Z","summary":"Interface 4 created",
				"config":{"interfaces":{"wireguard":{"wg0":{"private-key":"********","port":"51820"}}}}}}`))
		case configVersionsPath + "/5/diff":
			w.Write([]byte(`{"code":200,"data":[
				{"op":"delete","path":["interfaces","dummy","dum1","address"],"value":null},
				{"op":"set","path":["interfaces","wireguard","wg0","port"],"value":"51820"},
				{"op":"set","path":["interfaces","wireguard","wg0","address"],"value":["10.0.0.1/30","10.0.1.1/30"]},
				{"op":"set","path":["firewall","ipv4","name","web","rule","10","log"],"value":{}}]}`))
		default:
			t.Errorf("unexpected path %s", r.URL.Path)
		}
	})

	versions, err := c.ListRouterConfigVersions(7, 0, 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(versions) != 2 || versions[0].Version != 5 || versions[0].Summary != "Interface 4 created" ||
		versions[0].CreatedOn != "2026-11-13T10:00:00.000Z" || versions[1].Version != 4 || versions[0].Config != nil {
		t.Fatalf("versions = %+v", versions)
	}

	v, err := c.GetRouterConfigVersion(7, 5)
	if err != nil {
		t.Fatal(err)
	}
	if v.Version != 5 || v.Summary != "Interface 4 created" ||
		string(v.Config) != `{"interfaces":{"wireguard":{"wg0":{"private-key":"********","port":"51820"}}}}` {
		t.Fatalf("version = %+v config %s", v, v.Config)
	}

	changes, err := c.GetRouterConfigVersionDiff(7, 5, 0)
	if err != nil {
		t.Fatal(err)
	}
	want := []struct {
		op, last, value string
	}{
		{"delete", "address", `null`},
		{"set", "port", `"51820"`},
		{"set", "address", `["10.0.0.1/30","10.0.1.1/30"]`},
		{"set", "log", `{}`},
	}
	if len(changes) != len(want) {
		t.Fatalf("changes = %+v", changes)
	}
	for i, w := range want {
		got := changes[i]
		if got.Op != w.op || got.Path[len(got.Path)-1] != w.last || string(got.Value) != w.value {
			t.Errorf("change %d = {%s %v %s}, want {%s …%s %s}", i, got.Op, got.Path, got.Value, w.op, w.last, w.value)
		}
	}
	if changes[3].Path[5] != "10" {
		t.Errorf("rule number path element = %q, want \"10\"", changes[3].Path[5])
	}
}

func TestPreviewRouterConfigRestoreDecodes(t *testing.T) {
	c := newSDKCoverageTestV3Client(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"code":200,"data":{"version":3,
			"changes":[{"op":"delete","path":["interfaces","wireguard","wg0"]},{"op":"set","path":["interfaces","dummy","dum1","address"]}],
			"needsSecret":[["interfaces","wireguard","wg1","private-key"]],"count":2,"digest":"abc123"}}`))
	})

	preview, err := c.PreviewRouterConfigRestore(7, 3)
	if err != nil {
		t.Fatal(err)
	}
	if preview.Version != 3 || preview.Count != 2 || preview.Digest != "abc123" || len(preview.Changes) != 2 ||
		preview.Changes[0].Op != "delete" || preview.Changes[0].Value != nil ||
		len(preview.NeedsSecret) != 1 || preview.NeedsSecret[0][3] != "private-key" {
		t.Fatalf("preview = %+v", preview)
	}
}

// expectedCount is sent even when zero.
func TestRestoreRouterConfigVersionSendsExactBody(t *testing.T) {
	c := newSDKCoverageTestV3Client(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("method = %s, want POST", r.Method)
		}
		if r.URL.Path != configVersionsPath+"/3/restore" {
			t.Errorf("path = %s", r.URL.Path)
		}
		body, _ := io.ReadAll(r.Body)
		if want := `{"confirm":true,"expectedCount":0,"expectedDigest":"abc123"}`; string(body) != want {
			t.Errorf("body = %s\nwant   %s", body, want)
		}
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"code":200,"data":{"version":9}}`))
	})

	resp, err := c.RestoreRouterConfigVersion(7, 3, RestoreRouterConfigVersionRequest{Confirm: true, ExpectedCount: 0, ExpectedDigest: "abc123"})
	if err != nil {
		t.Fatal(err)
	}
	if resp.Version != 9 {
		t.Fatalf("version = %d, want 9", resp.Version)
	}

	b, err := json.Marshal(RestoreRouterConfigVersionRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if want := `{"confirm":false,"expectedCount":0,"expectedDigest":""}`; string(b) != want {
		t.Fatalf("zero request = %s, want %s", b, want)
	}
}

// A missing version is not-found; a refused restore is not.
func TestRouterConfigHistoryNotFoundMapping(t *testing.T) {
	cases := []struct {
		name     string
		message  string
		call     func(c *V3Client) error
		notFound bool
	}{
		{"missing version detail", "Stored version does not exist.", func(c *V3Client) error {
			_, err := c.GetRouterConfigVersion(7, 999999)
			return err
		}, true},
		{"missing version diff", "Stored version does not exist.", func(c *V3Client) error {
			_, err := c.GetRouterConfigVersionDiff(7, 999999, 0)
			return err
		}, true},
		{"missing comparison version", "Stored comparison version does not exist.", func(c *V3Client) error {
			_, err := c.GetRouterConfigVersionDiff(7, 3, 999999)
			return err
		}, true},
		{"configuration moved", "The configuration moved. Read a fresh restore preview.", func(c *V3Client) error {
			_, err := c.RestoreRouterConfigVersion(7, 3, RestoreRouterConfigVersionRequest{Confirm: true, ExpectedCount: 1, ExpectedDigest: "x"})
			return err
		}, false},
		{"needs secrets", "This version needs secrets missing from the router.", func(c *V3Client) error {
			_, err := c.RestoreRouterConfigVersion(7, 3, RestoreRouterConfigVersionRequest{Confirm: true, ExpectedCount: 1, ExpectedDigest: "x"})
			return err
		}, false},
		{"router not ready", "This cloud router is not ready.", func(c *V3Client) error {
			_, err := c.PreviewRouterConfigRestore(7, 3)
			return err
		}, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c := newSDKCoverageTestV3Client(t, func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(http.StatusBadRequest)
				w.Write([]byte(`{"code":400,"message":"Your request is not valid.","errors":["` + tc.message + `"]}`))
			})
			err := tc.call(c)
			if err == nil {
				t.Fatal("err = nil, want an error")
			}
			if IsV3NotFound(err) != tc.notFound {
				t.Fatalf("IsV3NotFound(%v) = %v, want %v", err, IsV3NotFound(err), tc.notFound)
			}
		})
	}
}
