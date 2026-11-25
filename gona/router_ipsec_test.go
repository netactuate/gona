package gona

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
)

func TestRouterIPSecConfigDecodesDeadPeerDetection(t *testing.T) {
	var cfg RouterIPSecConfig
	if err := json.Unmarshal([]byte(`{"ikeGroup":{"doAutoRenegotiation":false,"deadPeerDetection":{"action":"restart","interval":10,"timeout":60},"keyExchangeVersion":2},"espGroup":{}}`), &cfg); err != nil {
		t.Fatal(err)
	}
	dpd := cfg.IKEGroup.DeadPeerDetection
	if dpd == nil || dpd.Action != "restart" || dpd.Interval != 10 || dpd.Timeout != 60 {
		t.Fatalf("dpd = %+v, want restart/10/60", dpd)
	}
	if cfg.IKEGroup.KeyExchangeVersion != 2 {
		t.Fatalf("keyExchangeVersion = %d, want 2", cfg.IKEGroup.KeyExchangeVersion)
	}

	for _, body := range []string{`{"ikeGroup":{"keyExchangeVersion":2},"espGroup":{}}`, `null`} {
		cfg = RouterIPSecConfig{}
		if err := json.Unmarshal([]byte(body), &cfg); err != nil {
			t.Fatalf("%s: %v", body, err)
		}
		if cfg.IKEGroup.DeadPeerDetection != nil {
			t.Errorf("%s: dpd = %+v, want nil", body, cfg.IKEGroup.DeadPeerDetection)
		}
	}
}

// A null config reads as Configured false.
func TestGetRouterIPSecConfigReportsConfigured(t *testing.T) {
	for _, tc := range []struct {
		data string
		want bool
	}{
		{`null`, false},
		{`{"ikeGroup":{"keyExchangeVersion":2},"espGroup":{"lifetimeSeconds":3600}}`, true},
	} {
		c := newSDKCoverageTestV3Client(t, func(w http.ResponseWriter, r *http.Request) {
			w.Write([]byte(`{"code":200,"data":` + tc.data + `}`))
		})
		cfg, err := c.GetRouterIPSecConfig(7)
		if err != nil {
			t.Fatalf("%s: %v", tc.data, err)
		}
		if cfg.Configured != tc.want {
			t.Errorf("%s: Configured = %v, want %v", tc.data, cfg.Configured, tc.want)
		}
		if !tc.want && (cfg.IKEGroup != RouterIPSecIKEGroup{} || cfg.ESPGroup != RouterIPSecESPGroup{}) {
			t.Errorf("%s: config = %+v, want zero", tc.data, cfg)
		}
	}
}

// DPD is sent in the IKE group only when set.
func TestUpdateRouterIPSecConfigRequestSendsDeadPeerDetectionOnlyWhenSet(t *testing.T) {
	req := UpdateRouterIPSecConfigRequest{
		IKEGroup: RouterIPSecIKEGroup{KeyExchangeVersion: 2, LifetimeSeconds: 28800, DHGroupNumber: 14, Encryption: "aes256", Hash: "sha256", PRF: "prfsha256"},
		ESPGroup: RouterIPSecESPGroup{LifetimeSeconds: 3600, Encryption: "aes256", Hash: "sha256"},
	}
	b, err := json.Marshal(req)
	if err != nil {
		t.Fatal(err)
	}
	if want := `{"ikeGroup":{"doAutoRenegotiation":false,"keyExchangeVersion":2,"lifetimeSeconds":28800,"dhGroupNumber":14,"encryption":"aes256","hash":"sha256","prf":"prfsha256"},"espGroup":{"lifetimeSeconds":3600,"encryption":"aes256","hash":"sha256"}}`; string(b) != want {
		t.Fatalf("body = %s\nwant   %s", b, want)
	}

	req.IKEGroup.DeadPeerDetection = &RouterIPSecDeadPeerDetection{Action: "restart", Interval: 10, Timeout: 60}
	b, err = json.Marshal(req)
	if err != nil {
		t.Fatal(err)
	}
	if want := `"deadPeerDetection":{"action":"restart","interval":10,"timeout":60}`; !strings.Contains(string(b), want) {
		t.Fatalf("body = %s, want it to contain %s", b, want)
	}
}

const ipsecPeerPath = "/cloud-routing/routers/7/config/vrfs/8/ipSec/peers/9"

// Initiate and terminate POST to the peer; a missing peer is not-found.
func TestRouterVRFIPSecPeerConnectionActions(t *testing.T) {
	type call func(c *V3Client) (*RouterVRFIPSecPeerConnectionResponse, error)
	actions := []struct {
		name         string
		suffix       string
		swallowed    string
		swallowedRes string
		call         call
	}{
		{"initiate", "/initiate-connection", `{"code":200,"data":{"ipSecPeerId":9}}`, "", func(c *V3Client) (*RouterVRFIPSecPeerConnectionResponse, error) {
			return c.InitiateRouterVRFIPSecPeerConnection(7, 8, 9)
		}},
		{"terminate", "/terminate-connection", `{"code":200,"data":{"ipSecPeerId":9,"res":{"err":"connection refused"}}}`, `{"err":"connection refused"}`, func(c *V3Client) (*RouterVRFIPSecPeerConnectionResponse, error) {
			return c.TerminateRouterVRFIPSecPeerConnection(7, 8, 9)
		}},
	}
	for _, action := range actions {
		cases := []struct {
			name       string
			status     int
			body       string
			wantErr    bool
			notFound   bool
			wantResult string
		}{
			{name: "ok", status: 200, body: `{"code":200,"data":{"ipSecPeerId":9}}`},
			{name: "agent error swallowed", status: 200, body: action.swallowed, wantResult: action.swallowedRes},
			{name: "no connection", status: 400, body: `{"code":400,"message":"Your request is not valid.","errors":["The peer does not exist or has no connection to ` + action.name + `."]}`, wantErr: true, notFound: true},
			{name: "router not ready", status: 400, body: `{"code":400,"message":"Your request is not valid.","errors":["This cloud router is not ready so this request is not available yet."]}`, wantErr: true},
		}
		for _, tc := range cases {
			t.Run(action.name+"/"+tc.name, func(t *testing.T) {
				c := newSDKCoverageTestV3Client(t, func(w http.ResponseWriter, r *http.Request) {
					if r.Method != http.MethodPost {
						t.Errorf("method = %s, want POST", r.Method)
					}
					if r.URL.Path != ipsecPeerPath+action.suffix {
						t.Errorf("path = %s, want %s", r.URL.Path, ipsecPeerPath+action.suffix)
					}
					if r.Body != nil {
						if body, _ := io.ReadAll(r.Body); len(body) != 0 {
							t.Errorf("body = %s, want none", body)
						}
					}
					w.WriteHeader(tc.status)
					w.Write([]byte(tc.body))
				})
				resp, err := action.call(c)
				if (err != nil) != tc.wantErr {
					t.Fatalf("err = %v, wantErr %v", err, tc.wantErr)
				}
				if IsV3NotFound(err) != tc.notFound {
					t.Fatalf("IsV3NotFound(%v) = %v, want %v", err, IsV3NotFound(err), tc.notFound)
				}
				if tc.wantErr {
					return
				}
				if resp.IPSecPeerID != 9 {
					t.Errorf("ipSecPeerId = %d, want 9", resp.IPSecPeerID)
				}
				if string(resp.Result) != tc.wantResult {
					t.Errorf("result = %s, want %q", resp.Result, tc.wantResult)
				}
			})
		}
	}
}

func TestTerminateRouterVRFIPSecPeerConnectionNotFoundTextIn200(t *testing.T) {
	c := newSDKCoverageTestV3Client(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"code":200,"data":{"ipSecPeerId":9,"res":{"out":"Not found: no active SA"}}}`))
	})
	_, err := c.TerminateRouterVRFIPSecPeerConnection(7, 8, 9)
	if !IsV3NotFound(err) {
		t.Fatalf("err = %v, want IsV3NotFound for a 200 whose res says Not found", err)
	}
}
