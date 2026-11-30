package gona

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func TestRedactBodyCredentialFields(t *testing.T) {
	fields := []string{
		"password", "root_password", "rootpass", "rescue_pass", "force_password", "ipmi_cxpass",
		"kubeconfig", "token", "access_token", "subject_token", "accessKey", "access_key",
		"secretKey", "secret_key", "secret", "secret_value", "api_key", "key", "idempotency-key",
		"privateKey", "private_key", "private-key", "preSharedKey", "pskSecret", "md5Secret",
		"authentication", "Password", "API-KEY",
	}
	for _, field := range fields {
		t.Run(field, func(t *testing.T) {
			sentinel := "SENTINEL-" + field
			body, err := json.Marshal(map[string]interface{}{"data": map[string]interface{}{
				"credentials": []map[string]string{{field: sentinel}},
			}})
			if err != nil {
				t.Fatal(err)
			}
			got := redactBody("router/1/vrf/2", body)
			if strings.Contains(got, sentinel) || !strings.Contains(got, "[redacted]") {
				t.Fatalf("credential was not redacted: %s", got)
			}
		})
	}
}

func TestRedactBodyFormCredentialFields(t *testing.T) {
	for _, field := range []string{"root_password", "rootpass", "subject_token", "preSharedKey", "md5Secret"} {
		t.Run(field, func(t *testing.T) {
			sentinel := "SENTINEL-" + field
			body := url.Values{field: {sentinel}, "hostname": {"web1"}}.Encode()
			got := redactBody("router/1/vrf/2", []byte(body))
			if strings.Contains(got, sentinel) || !strings.Contains(got, "[redacted]") || !strings.Contains(got, "hostname=web1") {
				t.Fatalf("unsafe or overbroad form redaction: %s", got)
			}
		})
	}
}

func TestRedactBodyKeepsNonSecretFields(t *testing.T) {
	fields := []string{
		"publicKey", "certificate", "ssh_key", "ssh_key_id", "sshKeyId", "keyId", "ipKey", "userKey",
		"sslCertificateId", "token_type", "token_ttl", "set_root_password", "hasPassword", "needsSecret",
		"private", "privateIpAddress", "privateEndpointEnabled", "keyExchangeVersion", "secret_list_id",
		"permission_key", "fingerprint", "name", "ipmi_cxuser",
	}
	for _, field := range fields {
		t.Run(field, func(t *testing.T) {
			sentinel := "VISIBLE-" + field
			body, err := json.Marshal(map[string]interface{}{"data": map[string]string{field: sentinel}})
			if err != nil {
				t.Fatal(err)
			}
			got := redactBody("router/1/vrf/2", body)
			var decoded struct {
				Data map[string]string `json:"data"`
			}
			if err := json.Unmarshal([]byte(got), &decoded); err != nil {
				t.Fatal(err)
			}
			if decoded.Data[field] != sentinel {
				t.Fatalf("non-secret value changed: %s", got)
			}
		})
	}
}

func TestErrorStringsRedactBody(t *testing.T) {
	for _, tc := range []struct {
		name     string
		v2       bool
		status   int
		code     int
		notFound bool
	}{
		{name: "v3 HTTP error", status: 400, code: 400},
		{name: "v3 code error", status: 200, code: 400},
		{name: "v3 not found", status: 404, code: 404, notFound: true},
		{name: "v3 unmarshal error", status: 400, code: 400},
		{name: "v2 error", v2: true, status: 400, code: 400},
		{name: "v2 not found", v2: true, status: 404, code: 404, notFound: true},
		{name: "v2 contract refused", v2: true, status: 412, code: 412},
	} {
		t.Run(tc.name, func(t *testing.T) {
			body := fmt.Sprintf(`{"code":%d,"data":{"privateKey":"SENTINEL-err"}}`, tc.code)
			if tc.name == "v3 unmarshal error" {
				body = `{"code":"invalid","data":{"privateKey":"SENTINEL-err"}}`
			}
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(tc.status)
				fmt.Fprint(w, body)
			}))
			defer server.Close()
			var err error
			if tc.v2 {
				err = NewClientCustom("test-key", server.URL+"/").get(context.Background(), "router/1/vrf/2", nil)
			} else {
				_, err = NewV3Client("test-key", server.URL+"/").doRequest(http.MethodGet, "router/1/vrf/2", nil)
			}
			if err == nil {
				t.Fatal("expected error")
			}
			if strings.Contains(err.Error(), "SENTINEL-err") || !strings.Contains(err.Error(), "[redacted]") {
				t.Fatalf("error body was not redacted: %v", err)
			}
			if tc.name == "v2 contract refused" {
				var e *ContractError
				if !errors.As(err, &e) {
					t.Fatalf("expected ContractError: %v", err)
				}
				if e.Body != `{"privateKey":"SENTINEL-err"}` {
					t.Fatalf("stored body changed: %s", e.Body)
				}
			}
			if tc.notFound {
				if tc.v2 {
					var e *NotFoundError
					if !errors.As(err, &e) {
						t.Fatalf("expected NotFoundError: %v", err)
					}
					if e.Body != `{"privateKey":"SENTINEL-err"}` {
						t.Fatalf("stored body changed: %s", e.Body)
					}
				} else {
					var e *V3NotFoundError
					if !errors.As(err, &e) {
						t.Fatalf("expected V3NotFoundError: %v", err)
					}
					if e.Body != body {
						t.Fatalf("stored body changed: %s", e.Body)
					}
				}
			}
		})
	}
}

// TestMoreErrorStringsRedactBody covers the remaining error paths that embed a response body.
func TestMoreErrorStringsRedactBody(t *testing.T) {
	for _, tc := range []struct {
		name   string
		status int
		body   string
		call   func(base string) error
	}{
		{
			name:   "v2 unmarshal error",
			status: 400,
			body:   `{"code":"invalid","data":{"privateKey":"SENTINEL-more"}}`,
			call: func(base string) error {
				return NewClientCustom("test-key", base+"/").get(context.Background(), "router/1/vrf/2", nil)
			},
		},
		{
			name:   "v2 validation fields",
			status: 422,
			body:   `{"code":422,"message":"invalid","fields":{"md5Secret":"SENTINEL-more","name":"too long"}}`,
			call: func(base string) error {
				return NewClientCustom("test-key", base+"/").get(context.Background(), "router/1/vrf/2", nil)
			},
		},
		{
			name:   "v2 validation nested field",
			status: 422,
			body:   `{"code":422,"message":"invalid","fields":{"peer":{"preSharedKey":"SENTINEL-more"},"name":"too long"}}`,
			call: func(base string) error {
				return NewClientCustom("test-key", base+"/").get(context.Background(), "router/1/vrf/2", nil)
			},
		},
		{
			name:   "support raw error",
			status: 500,
			body:   `{"data":{"secretKey":"SENTINEL-more"}}`,
			call: func(base string) error {
				_, err := NewClientCustom("test-key", base+"/").getRaw(context.Background(), "support/attachment")
				return err
			},
		},
		{
			name:   "contract usage error",
			status: 400,
			body:   `{"result":"error","code":400,"message":"bad","data":{"preSharedKey":"SENTINEL-more"}}`,
			call: func(base string) error {
				_, err := NewClientCustom("test-key", base+"/").GetContractUsage()
				return err
			},
		},
		{
			name:   "v3 not found on secrets path",
			status: 404,
			body:   `{"code":404,"data":{"value":"SENTINEL-more"}}`,
			call: func(base string) error {
				_, err := NewV3Client("test-key", base+"/").doRequest(http.MethodGet, "secrets/7", nil)
				return err
			},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(tc.status)
				fmt.Fprint(w, tc.body)
			}))
			defer server.Close()
			err := tc.call(server.URL)
			if err == nil {
				t.Fatal("expected error")
			}
			if strings.Contains(err.Error(), "SENTINEL-more") || !strings.Contains(err.Error(), "[redacted]") {
				t.Fatalf("error body was not redacted: %v", err)
			}
			if strings.HasPrefix(tc.name, "v2 validation") && !strings.Contains(err.Error(), "too long") {
				t.Fatalf("non-secret validation message lost: %v", err)
			}
		})
	}
}

func TestRedactBodyOIDCKeyValue(t *testing.T) {
	got := redactBody("/oidc/clients/9/keys", []byte(`{"data":{"keys":[{"keyId":1,"type":"secret","value":"SENTINEL-oidc","publicKey":"pub"}]}}`))
	if strings.Contains(got, "SENTINEL-oidc") || !strings.Contains(got, "[redacted]") || !strings.Contains(got, `"publicKey":"pub"`) {
		t.Fatalf("OIDC key value not redacted or publicKey changed: %s", got)
	}
	if got := redactBody("router/1/vrf/2", []byte(`{"value":"plain"}`)); !strings.Contains(got, "plain") {
		t.Fatalf("value outside secrets and oidc paths changed: %s", got)
	}
}
