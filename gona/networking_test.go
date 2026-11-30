package gona

import (
	"net/http"
	"testing"
)

func TestGetCustomerVLANDecodesList(t *testing.T) {
	body := `[{"id":77,"name":"v77"}]`
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/cloud/networking/vlans/77" {
			t.Fatalf("path %s", r.URL.Path)
		}
		w.Write([]byte(`{"result":"success","code":200,"data":` + body + `}`))
	})
	v, err := c.GetCustomerVLAN(77)
	if err != nil || v.ID != 77 {
		t.Fatalf("GetCustomerVLAN: %+v %v", v, err)
	}
	body = `[]`
	if _, err := c.GetCustomerVLAN(77); !IsNotFound(err) {
		t.Fatalf("want not found, got %v", err)
	}
}
