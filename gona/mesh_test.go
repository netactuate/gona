package gona

import (
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
)

// meshJoinClient answers a mesh join with status and respBody and stores the request body in *got.
func meshJoinClient(t *testing.T, status int, respBody string, got *string) *V3Client {
	t.Helper()
	return newSDKCoverageTestV3Client(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/cloud-routing/meshes/5/routers" {
			t.Fatalf("request = %s %s, want POST /cloud-routing/meshes/5/routers", r.Method, r.URL.Path)
		}
		body, _ := io.ReadAll(r.Body)
		*got = string(body)
		w.WriteHeader(status)
		w.Write([]byte(respBody))
	})
}

// A join without the flag sends only routerId.
func TestAddRouterToMeshWithoutConfirmSendsOnlyRouterID(t *testing.T) {
	var got string
	c := meshJoinClient(t, http.StatusOK, `{"code":200,"data":{}}`, &got)

	if err := c.AddRouterToMesh(5, &AddMeshRouterRequest{RouterID: 7}); err != nil {
		t.Fatalf("AddRouterToMesh error: %v", err)
	}
	if got != `{"routerId":7}` {
		t.Fatalf("body = %s, want {\"routerId\":7}", got)
	}
}

func TestAddRouterToMeshSendsConfirmAsnChange(t *testing.T) {
	var got string
	c := meshJoinClient(t, http.StatusOK, `{"code":200,"data":{}}`, &got)

	confirm := true
	if err := c.AddRouterToMesh(5, &AddMeshRouterRequest{RouterID: 7, ConfirmAsnChange: &confirm}); err != nil {
		t.Fatalf("AddRouterToMesh error: %v", err)
	}
	if got != `{"routerId":7,"confirmAsnChange":true}` {
		t.Fatalf("body = %s, want {\"routerId\":7,\"confirmAsnChange\":true}", got)
	}
}

// A 409 is an error, not a not-found.
func TestAddRouterToMeshConflictIsAnErrorNotNotFound(t *testing.T) {
	const msg = "This router uses AS 64999. Joining MagicMesh changes it to AS 65432 and resets its router ID. Confirm to continue."
	var got string
	c := meshJoinClient(t, http.StatusConflict, `{"code":409,"message":"`+msg+`"}`, &got)

	err := c.AddRouterToMesh(5, &AddMeshRouterRequest{RouterID: 7})
	if err == nil {
		t.Fatal("want an error")
	}
	if IsV3NotFound(err) {
		t.Fatalf("a 409 must not be not-found: %v", err)
	}
	var nf *V3NotFoundError
	if errors.As(err, &nf) {
		t.Fatalf("a 409 must not be a V3NotFoundError: %v", err)
	}
	if !strings.Contains(err.Error(), "Confirm to continue") || !strings.Contains(err.Error(), "HTTP 409") {
		t.Fatalf("error = %v, want the API's 409 message", err)
	}
}
