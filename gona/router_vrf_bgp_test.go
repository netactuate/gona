package gona

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestRouterVRFBGPConfigDecodesBGPRouterID(t *testing.T) {
	var cfg RouterVRFBGPConfig
	if err := json.Unmarshal([]byte(`{"localAsn":"65010","routerId":"10.255.0.1","bgpRouterId":"10.255.0.1","networks":[],"neighbors":[]}`), &cfg); err != nil {
		t.Fatal(err)
	}
	if cfg.BGPRouterID == nil || *cfg.BGPRouterID != "10.255.0.1" {
		t.Fatalf("bgpRouterId = %v, want 10.255.0.1", cfg.BGPRouterID)
	}

	for _, body := range []string{`{"localAsn":null,"routerId":null,"bgpRouterId":null}`, `{"localAsn":"65010"}`} {
		cfg = RouterVRFBGPConfig{}
		if err := json.Unmarshal([]byte(body), &cfg); err != nil {
			t.Fatal(err)
		}
		if cfg.BGPRouterID != nil {
			t.Errorf("%s: bgpRouterId = %v, want nil", body, *cfg.BGPRouterID)
		}
	}
}

// bgpRouterId is omitted when nil.
func TestUpdateRouterVRFBGPRequestSendsBGPRouterIDOnlyWhenSet(t *testing.T) {
	asn := "65010"
	req := UpdateRouterVRFBGPRequest{Networks: []RouterVRFBGPNetwork{{Subnet: "192.0.2.0/24"}}, ASN: &RouterVRFBGPASN{Local: &asn}}
	b, err := json.Marshal(req)
	if err != nil {
		t.Fatal(err)
	}
	if want := `{"networks":[{"subnet":"192.0.2.0/24"}],"asn":{"local":"65010"}}`; string(b) != want {
		t.Fatalf("body = %s\nwant   %s", b, want)
	}

	id := "10.255.0.1"
	req.BGPRouterID = &id
	b, err = json.Marshal(req)
	if err != nil {
		t.Fatal(err)
	}
	if want := `"bgpRouterId":"10.255.0.1"`; !strings.Contains(string(b), want) {
		t.Fatalf("body = %s, want it to contain %s", b, want)
	}
}
