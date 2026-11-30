package gona

import (
	"net/http"
	"testing"
)

func TestPackageListsDecodeEmptyArrayAndKeyedObject(t *testing.T) {
	body := `[]`
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"result":"success","code":200,"data":` + body + `}`))
	})
	colo, err := c.GetColocationPackages()
	if err != nil || len(colo) != 0 {
		t.Fatalf("empty colo: %v %v", colo, err)
	}
	transit, err := c.GetTransitPackages()
	if err != nil || len(transit) != 0 {
		t.Fatalf("empty transit: %v %v", transit, err)
	}

	body = `{"502":{"mbpkgid":502},"501":{"mbpkgid":501}}`
	colo, err = c.GetColocationPackages()
	if err != nil || len(colo) != 2 || colo[0].MBPkgID != 501 {
		t.Fatalf("keyed colo: %v %v", colo, err)
	}
	transit, err = c.GetTransitPackages()
	if err != nil || len(transit) != 2 || transit[1].MBPkgID != 502 {
		t.Fatalf("keyed transit: %v %v", transit, err)
	}
}

func TestGetPackageWithoutPackageIsNotFound(t *testing.T) {
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"result":"success","code":200,"data":{"datacenter":null}}`))
	})
	if _, err := c.GetColocationPackage(1); !IsNotFound(err) {
		t.Fatalf("colo: want not found, got %v", err)
	}
	if _, err := c.GetTransitPackage(1); !IsNotFound(err) {
		t.Fatalf("transit: want not found, got %v", err)
	}
}
