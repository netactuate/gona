package gona

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"testing"
)

func TestDoReturnsEveryRefusal(t *testing.T) {
	for name, body := range map[string]string{
		"422 without fields":    `{"result":"error","message":"This tag is locked and cannot be removed","data":null,"code":422}`,
		"422 on mbpkgid":        `{"result":"error","message":"validation_failed","code":422,"fields":{"mbpkgid":["The server is locked by owner (delete protection enabled)."]}}`,
		"422 busy on mbpkgid":   `{"result":"error","message":"validation_failed","code":422,"fields":{"mbpkgid":["mbpkgid, validate_is_control, Sorry, another job is still processing. Please wait for it to complete."]}}`,
		"422 network interface": `{"result":"error","message":"This network interface is already assigned to the server","data":null,"code":422}`,
	} {
		msg := body
		c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusUnprocessableEntity)
			w.Write([]byte(msg))
		})
		err := c.get(context.Background(), "x", nil)
		if err == nil || IsNotFound(err) {
			t.Errorf("%s: want a plain error, got %v", name, err)
			continue
		}
		var parsed map[string]interface{}
		json.Unmarshal([]byte(msg), &parsed)
		if m, _ := parsed["message"].(string); m != "validation_failed" && !strings.Contains(err.Error(), m) {
			t.Errorf("%s: error lost the API's message: %v", name, err)
		}
	}

	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnprocessableEntity)
		w.Write([]byte(`{"result":"error","message":"validation_failed","code":422,"fields":{"mbpkgid":["The mbpkgid must be a valid mbpkgid"]}}`))
	})
	if err := c.get(context.Background(), "x", nil); !IsNotFound(err) {
		t.Errorf("invalid mbpkgid: want not-found, got %v", err)
	}
}
