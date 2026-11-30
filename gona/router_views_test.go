package gona

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
)

// Each call's method, path and query.
func TestRouterViewsPathsAndQuery(t *testing.T) {
	cases := []struct {
		name       string
		wantMethod string
		wantPath   string
		wantQuery  string
		body       string
		call       func(c *V3Client) error
	}{
		{"constants", http.MethodGet, "/cloud-routing/constants", "", `{}`, func(c *V3Client) error {
			_, err := c.GetRouterConstants()
			return err
		}},
		{"summary", http.MethodGet, "/cloud-routing/routers/summary", "ids=7%2C9&limit=100", `[]`, func(c *V3Client) error {
			_, err := c.GetRouterSummaries([]int{7, 9})
			return err
		}},
		{"attachable targets", http.MethodGet, "/cloud-routing/routers/7/attachable-targets", "", `{}`, func(c *V3Client) error {
			_, err := c.GetRouterAttachableTargets(7)
			return err
		}},
		{"delete impact", http.MethodGet, "/cloud-routing/routers/7/delete-impact", "", `{"remoteHalves":[]}`, func(c *V3Client) error {
			_, err := c.GetRouterDeleteImpact(7)
			return err
		}},
		{"events", http.MethodGet, "/cloud-routing/routers/7/events", "", `[]`, func(c *V3Client) error {
			_, err := c.ListRouterEvents(7, 0, 0)
			return err
		}},
		{"events paged", http.MethodGet, "/cloud-routing/routers/7/events", "before=40&limit=10", `[]`, func(c *V3Client) error {
			_, err := c.ListRouterEvents(7, 10, 40)
			return err
		}},
		{"meshes", http.MethodGet, "/cloud-routing/routers/7/meshes", "", `[]`, func(c *V3Client) error {
			_, err := c.ListRouterMeshes(7)
			return err
		}},
		{"mesh impact", http.MethodGet, "/cloud-routing/routers/7/mesh-impact", "", `{}`, func(c *V3Client) error {
			_, err := c.GetRouterMeshImpact(7)
			return err
		}},
		{"peer candidates", http.MethodGet, "/cloud-routing/routers/7/peer-candidates", "", `[]`, func(c *V3Client) error {
			_, err := c.ListRouterPeerCandidates(7)
			return err
		}},
		{"save", http.MethodPost, "/cloud-routing/routers/7/config/save", "", `{"routerId":7,"version":12}`, func(c *V3Client) error {
			_, err := c.SaveRouterConfig(7)
			return err
		}},
		{"firewall counters", http.MethodGet, "/cloud-routing/routers/7/view/firewall", "", `{"data":[],"partial":true}`, func(c *V3Client) error {
			_, err := c.GetRouterFirewallCounters(7)
			return err
		}},
		{"ipsec peer state", http.MethodGet, "/cloud-routing/routers/7/view/ipSec/peers", "", `{"peers":[]}`, func(c *V3Client) error {
			_, err := c.GetRouterIPSecPeerStates(7)
			return err
		}},
		{"legs", http.MethodGet, "/cloud-routing/routers/7/view/routing/8/legs", "", `[]`, func(c *V3Client) error {
			_, err := c.GetRouterRoutingLegs(7, 8, RouterRoutingLegsOptions{})
			return err
		}},
		{"legs with options", http.MethodGet, "/cloud-routing/routers/7/view/routing/8/legs", "legId=interface%3A12&live=false&window=24h", `[]`, func(c *V3Client) error {
			_, err := c.GetRouterRoutingLegs(7, 8, RouterRoutingLegsOptions{NoLive: true, LegID: "interface:12", Window: "24h"})
			return err
		}},
		{"live", http.MethodGet, "/cloud-routing/routers/7/view/routing/8/live", "", `{}`, func(c *V3Client) error {
			_, err := c.GetRouterRoutingLive(7, 8, nil)
			return err
		}},
		{"live with views", http.MethodGet, "/cloud-routing/routers/7/view/routing/8/live", "views=interfaces%3A4%2Croutes%3A6", `{}`, func(c *V3Client) error {
			_, err := c.GetRouterRoutingLive(7, 8, []RouterRoutingViewSelector{{Name: "interfaces", IPVersion: 4}, {Name: "routes", IPVersion: 6, Filter: "bgp"}})
			return err
		}},
		{"show", http.MethodPost, "/cloud-routing/routers/7/view/show/8", "", `{"command":"bgp-summary","output":{}}`, func(c *V3Client) error {
			_, err := c.ShowRouterVRF(7, 8, RouterShowRequest{Command: "bgp-summary"})
			return err
		}},
		{"wireguard peers", http.MethodGet, "/cloud-routing/routers/7/config/vrfs/8/interfaces/9/wireguard-peers", "", `[]`, func(c *V3Client) error {
			_, err := c.ListRouterVRFInterfaceWireguardPeers(7, 8, 9)
			return err
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c := newSDKCoverageTestV3Client(t, func(w http.ResponseWriter, r *http.Request) {
				if r.Method != tc.wantMethod {
					t.Errorf("method = %s, want %s", r.Method, tc.wantMethod)
				}
				if r.URL.Path != tc.wantPath {
					t.Errorf("path = %s, want %s", r.URL.Path, tc.wantPath)
				}
				q := r.URL.Query()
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

// GetRouterSummaries rejects no IDs or too many before any request.
func TestGetRouterSummariesNeedsIDs(t *testing.T) {
	c := newSDKCoverageTestV3Client(t, func(w http.ResponseWriter, r *http.Request) {
		t.Fatalf("unexpected request %s", r.URL.Path)
	})
	if _, err := c.GetRouterSummaries(nil); err == nil {
		t.Fatal("no IDs: want an error")
	}
	if _, err := c.GetRouterSummaries(make([]int, 101)); err == nil {
		t.Fatal("101 IDs: want an error")
	}
}

func TestShowRouterVRFSendsOnlySetFields(t *testing.T) {
	c := newSDKCoverageTestV3Client(t, func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		if string(body) != `{"command":"bgp-neighbor","neighbor":"192.0.2.1"}` {
			t.Errorf("body = %s", body)
		}
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"code":200,"data":{"command":"bgp-neighbor","output":{"192.0.2.1":{"bgpState":"Established"}},"readAt":"2026-11-24T10:00:00.000Z"}}`))
	})
	show, err := c.ShowRouterVRF(7, 8, RouterShowRequest{Command: "bgp-neighbor", Neighbor: "192.0.2.1"})
	if err != nil {
		t.Fatal(err)
	}
	if show.Command != "bgp-neighbor" || show.ReadAt != "2026-11-24T10:00:00.000Z" || !strings.Contains(string(show.Output), "Established") {
		t.Fatalf("show = %+v", show)
	}
}

func TestRouterViewsDecode(t *testing.T) {
	bodies := map[string]string{
		"/cloud-routing/constants": `{"labels":{"connectionKinds":{"gre":"GRE tunnels"},"configState":{"converged":"Up to date"},
			"legKind":{"ipsec-peer":"IPsec peer"},"ownedBy":{"you":"You"}},
			"templates":{"basis":{"bgp.ok":"{established} of {configured} up"},"evidence":{"wg.none":"WireGuard handshake not seen."},"tooltip":{}},
			"fallbacks":{"notReported":"Not reported"}}`,
		"/cloud-routing/routers/summary": `[{"routerId":7,"name":"r7","description":null,"status":"online","ipv4Address":"198.51.100.7",
			"hasDefaultVrf":true,"meshId":22,"canJoinMagicMesh":false,
			"location":{"id":3,"name":"LAX","flag":"us","longitude":-118.4,"latitude":33.9},
			"dates":{"ready":"2026-11-01T00:00:00.000Z","created":"2026-10-31T00:00:00.000Z"},
			"connectionKinds":{"attachments":1,"gre":2,"ipsec":0,"bgp":3,"static":1,"wireguard":0,"mesh":2},
			"meshes":[{"meshId":22,"name":"m","routerId":7,"routerName":"r7","pop":"LAX","configState":"converged","address":"10.255.0.7"}],
			"vrfCount":1,"legs":{"total":9,"up":null,"down":null,"unmeasured":9},"bgp":{"configured":5,"established":null},
			"changed":"2026-11-20T00:00:00.000Z",
			"health":{"reach":{"state":"measured","basisCode":"reach.ok","basisParams":{}},"config":{"state":"measured","basisCode":"config.ok","basisParams":{}},
				"bgp":{"state":"not_instrumented","basisCode":"bgp.pending","basisParams":{}},
				"tunnels":{"state":"not_instrumented","basisCode":"tunnels.not_measured","basisParams":{"configured":2}},
				"attach":{"state":"not_instrumented","basisCode":"attach.not_measured","basisParams":{"configured":1}}},
			"meta":{"freshness":{},"degraded":true,"live":"ready"}},
			{"routerId":9,"name":"r9","status":"offline","meshId":null,"location":{},"dates":{},"connectionKinds":null,"vrfCount":null,
			"legs":null,"bgp":{"configured":null,"established":null},"changed":null,"health":{},"meta":{"degraded":true,"live":"ready"}}]`,
		"/cloud-routing/routers/7/attachable-targets": `{"vlan":{"available":true,"targets":[{"customerVlanId":41,"name":"backend","vlanTag":1041}]},
			"physical-port":{"available":false,"targets":[]},"vpc":{"available":false,"targets":[]},"mesh-endpoint":{"available":false,"targets":[]}}`,
		"/cloud-routing/routers/7/delete-impact": `{"remoteHalves":[{"routerId":9,"name":"r9","label":"Cloud Router r9","objects":[
			{"kind":"tunnel","id":31,"name":"to-r7","label":"GRE tunnel to-r7"},{"kind":"bgp-neighbor","id":"55","name":"10.0.0.1","label":"BGP neighbor 10.0.0.1"}]}]}`,
		"/cloud-routing/routers/7/events": `[{"eventId":41,"occurredOn":"2026-11-20T10:00:00.000Z","type":"config.created","severity":"info",
			"subjectKind":"interfaceId","subjectId":12,"vrfId":8,"summary":"Interface 12 created","configVersion":5},
			{"eventId":40,"occurredOn":"2026-11-20T09:00:00.000Z","type":"router.ready","severity":"info","subjectKind":null,"subjectId":null,
			"vrfId":null,"summary":"Router ready","configVersion":null}]`,
		"/cloud-routing/routers/7/meshes": `[{"meshId":22,"name":null,"routerId":7,"routerName":"r7","pop":null,"configState":"unknown","address":null}]`,
		"/cloud-routing/routers/7/mesh-impact": `{"allowed":false,"currentAsn":64512,"meshAsn":65432,"routerIdChange":{"from":null,"to":"10.255.0.7"},
			"customerNeighbors":2,"redistributeStatic":true,"reason":"This router's BGP uses AS 64512 with customer sessions."}`,
		"/cloud-routing/routers/7/peer-candidates": `[{"routerId":9,"name":"r9","ipv4Address":"198.51.100.9","addresses":["10.0.0.2","2001:db8::2"]}]`,
		"/cloud-routing/routers/7/view/firewall": `{"data":[{"family":"ipv4","chain":"forward","ruleset":"cst4","rules":[
			{"rule":10,"action":"accept","protocol":"tcp","packets":12,"bytes":3400},{"rule":"default","action":"drop","protocol":"all","packets":0,"bytes":0}],
			"rulesetId":4,"name":"web"},{"family":"ipv4","chain":"input","ruleset":"filter","rules":[]}],"partial":true}`,
		"/cloud-routing/routers/7/view/ipSec/peers": `{"peers":[{"ipSecPeerId":3,"initiator-spi":"c1a2","responder-spi":"d3b4","state":"ESTABLISHED"}]}`,
	}
	c := newSDKCoverageTestV3Client(t, func(w http.ResponseWriter, r *http.Request) {
		body, ok := bodies[r.URL.Path]
		if !ok {
			t.Errorf("unexpected path %s", r.URL.Path)
		}
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"code":200,"data":` + body + `}`))
	})

	constants, err := c.GetRouterConstants()
	if err != nil {
		t.Fatal(err)
	}
	if constants.Labels.ConnectionKinds["gre"] != "GRE tunnels" || constants.Labels.LegKind["ipsec-peer"] != "IPsec peer" ||
		constants.Templates.Basis["bgp.ok"] != "{established} of {configured} up" || constants.Fallbacks["notReported"] != "Not reported" {
		t.Fatalf("constants = %+v", constants)
	}

	summaries, err := c.GetRouterSummaries([]int{7, 9})
	if err != nil {
		t.Fatal(err)
	}
	if len(summaries) != 2 {
		t.Fatalf("summaries = %+v", summaries)
	}
	s := summaries[0]
	if s.RouterID != 7 || s.Status != "online" || s.MeshID == nil || *s.MeshID != 22 || s.Location.Name != "LAX" ||
		s.ConnectionKinds == nil || s.ConnectionKinds.GRE != 2 || s.ConnectionKinds.Mesh != 2 || s.Legs.Total != 9 ||
		*s.BGP.Configured != 5 || s.BGP.Established != nil || s.Health.BGP.BasisCode != "bgp.pending" || !s.Meta.Degraded ||
		len(s.Meshes) != 1 || s.Meshes[0].ConfigState != "converged" {
		t.Fatalf("summary 7 = %+v", s)
	}
	if s = summaries[1]; s.ConnectionKinds != nil || s.VRFCount != nil || s.Legs != nil || s.MeshID != nil {
		t.Fatalf("summary 9 = %+v", s)
	}

	targets, err := c.GetRouterAttachableTargets(7)
	if err != nil {
		t.Fatal(err)
	}
	if !targets.VLAN.Available || len(targets.VLAN.Targets) != 1 || targets.VLAN.Targets[0].VLANTag != 1041 || targets.VPC.Available {
		t.Fatalf("targets = %+v", targets)
	}

	impact, err := c.GetRouterDeleteImpact(7)
	if err != nil {
		t.Fatal(err)
	}
	if len(impact.RemoteHalves) != 1 || len(impact.RemoteHalves[0].Objects) != 2 || impact.RemoteHalves[0].Objects[0].ID != "31" ||
		impact.RemoteHalves[0].Objects[1].ID != "55" {
		t.Fatalf("delete impact = %+v", impact)
	}

	events, err := c.ListRouterEvents(7, 0, 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(events) != 2 || events[0].SubjectID != "12" || *events[0].VRFID != 8 || *events[0].ConfigVersion != 5 ||
		events[1].SubjectID != "" || events[1].SubjectKind != nil || events[1].VRFID != nil {
		t.Fatalf("events = %+v", events)
	}

	meshes, err := c.ListRouterMeshes(7)
	if err != nil {
		t.Fatal(err)
	}
	if len(meshes) != 1 || meshes[0].MeshID != 22 || meshes[0].Name != nil || meshes[0].ConfigState != "unknown" {
		t.Fatalf("meshes = %+v", meshes)
	}

	meshImpact, err := c.GetRouterMeshImpact(7)
	if err != nil {
		t.Fatal(err)
	}
	if meshImpact.Allowed || *meshImpact.CurrentASN != 64512 || meshImpact.MeshASN != 65432 || meshImpact.RouterIDChange.From != nil ||
		*meshImpact.RouterIDChange.To != "10.255.0.7" || meshImpact.CustomerNeighbors != 2 || meshImpact.Reason == "" {
		t.Fatalf("mesh impact = %+v", meshImpact)
	}

	candidates, err := c.ListRouterPeerCandidates(7)
	if err != nil {
		t.Fatal(err)
	}
	if len(candidates) != 1 || candidates[0].RouterID != 9 || len(candidates[0].Addresses) != 2 {
		t.Fatalf("candidates = %+v", candidates)
	}

	counters, err := c.GetRouterFirewallCounters(7)
	if err != nil {
		t.Fatal(err)
	}
	if !counters.Partial || len(counters.Data) != 2 || *counters.Data[0].RulesetID != 4 || *counters.Data[0].Name != "web" ||
		counters.Data[0].Rules[0].Rule != "10" || counters.Data[0].Rules[1].Rule != "default" || counters.Data[0].Rules[0].Bytes != 3400 ||
		counters.Data[1].RulesetID != nil {
		t.Fatalf("counters = %+v", counters)
	}

	peers, err := c.GetRouterIPSecPeerStates(7)
	if err != nil {
		t.Fatal(err)
	}
	if len(peers) != 1 || peers[0].IPSecPeerID != 3 || peers[0].State != "ESTABLISHED" || peers[0].InitiatorSPI != "c1a2" {
		t.Fatalf("peers = %+v", peers)
	}
}

func TestRouterRoutingLegsAndLiveDecodeMeta(t *testing.T) {
	c := newSDKCoverageTestV3Client(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		switch r.URL.Path {
		case "/cloud-routing/routers/7/view/routing/8/legs":
			w.Write([]byte(`{"code":200,"data":[
				{"legId":"bgp-neighbor:55","kind":"bgp-neighbor","vrfId":8,
				"near":{"label":"peer-a","detail":"bgp-neighbor","ownedBy":"you"},
				"far":{"label":"peer-a","detail":"bgp-neighbor","address":"10.0.0.1","asn":64513},
				"config":{"objectId":55,"endpoint":"/cloud-routing/routers/7/config/vrfs/8/bgp/neighbors/55","adminDown":false},
				"live":{"rawState":"Established","state":"measured","sessionState":"Established","evidenceCode":"leg.view",
					"verdict":{"level":"pass"},"since":"2026-11-24T09:00:00.000Z","prefixes":{"received":12,"sent":null},"mbps":null},
				"underlying":{"kind":"tunnel","id":31,"name":"gre-a","state":"measured"},
				"freshness":{"configReadAt":"2026-11-24T10:00:00.000Z","liveReadAt":"2026-11-24T10:00:01.000Z"}},
				{"legId":"mesh-peer:10.255.0.9","kind":"mesh-leg","vrfId":8,"near":{"label":"MagicMesh","detail":"BGP mesh peer","ownedBy":"netactuate"},
				"far":{"label":"r9","address":"10.255.0.9","detail":"MagicMesh"},"config":{"adminDown":false},
				"live":{"rawState":null,"state":"unavailable","mbps":null,"pps":null},"freshness":{"configReadAt":null,"liveReadAt":null}}],
				"meta":{"freshness":{"/cloud-routing/routers/7/view/ipSec/peers":{"readAt":null,"state":"unreachable"}},"window":"1h",
				"health":{"state":"partial","down":0,"unmeasured":1},"routerName":"r7","stats":{"routes":4,"vrfs":1},"config":{},"liveUnreachable":true}}`))
		case "/cloud-routing/routers/7/view/routing/8/live":
			w.Write([]byte(`{"code":200,"data":{
				"routing":[{"name":"interfaces","ipVersion":4,"data":[{"interfaceId":12,"linkState":"up"}]},
					{"name":"ospf-neighbors","ipVersion":4,"state":"not_instrumented","reason":"OSPF neighbors are unavailable.","data":null}],
				"overview":null,"ipsec":{"peers":[{"ipSecPeerId":3,"state":"ESTABLISHED"}]}},
				"meta":{"readAt":"2026-11-24T10:00:00.000Z","stale":false,"freshness":{
					"/cloud-routing/routers/7/view/routing/8/overview":{"readAt":null,"state":"unreachable"}}}}`))
		default:
			t.Errorf("unexpected path %s", r.URL.Path)
		}
	})

	legs, err := c.GetRouterRoutingLegs(7, 8, RouterRoutingLegsOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if len(legs.Legs) != 2 || legs.Meta.Health.State != "partial" || legs.Meta.Health.Unmeasured != 1 || !legs.Meta.LiveUnreachable ||
		legs.Meta.Freshness["/cloud-routing/routers/7/view/ipSec/peers"].State != "unreachable" {
		t.Fatalf("legs = %+v", legs)
	}
	bgp := legs.Legs[0]
	if bgp.Config.ObjectID != "55" || *bgp.Far.ASN != 64513 || *bgp.Live.Prefixes.Received != 12 || bgp.Live.Prefixes.Sent != nil ||
		bgp.Underlying == nil || bgp.Underlying.ID != "31" || *bgp.Underlying.State != "measured" {
		t.Fatalf("bgp leg = %+v", bgp)
	}
	if mesh := legs.Legs[1]; mesh.Config.ObjectID != "" || mesh.Underlying != nil || mesh.Live.State != "unavailable" {
		t.Fatalf("mesh leg = %+v", mesh)
	}

	live, err := c.GetRouterRoutingLive(7, 8, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(live.Routing) != 2 || live.Routing[1].State != "not_instrumented" || live.Overview != nil || len(live.IPSec) != 1 ||
		live.ReadAt != "2026-11-24T10:00:00.000Z" || live.Freshness["/cloud-routing/routers/7/view/routing/8/overview"].State != "unreachable" {
		t.Fatalf("live = %+v", live)
	}
	var ifaces []map[string]interface{}
	if err := json.Unmarshal(live.Routing[0].Data, &ifaces); err != nil || len(ifaces) != 1 {
		t.Fatalf("interfaces view data %s: %v", live.Routing[0].Data, err)
	}
}

func TestRouterRoutingLiveNullSources(t *testing.T) {
	c := newSDKCoverageTestV3Client(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"code":200,"data":{"routing":null,"overview":null,"ipsec":null},"meta":{"readAt":"x","stale":true,"freshness":{}}}`))
	})
	live, err := c.GetRouterRoutingLive(7, 8, nil)
	if err != nil {
		t.Fatal(err)
	}
	if live.Routing != nil || live.Overview != nil || live.IPSec != nil || !live.Stale {
		t.Fatalf("live = %+v", live)
	}
}

func TestGetRouterRoutingLegsMissingLegIsNotFound(t *testing.T) {
	c := newSDKCoverageTestV3Client(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		w.Write([]byte(`{"code":404,"message":"The leg does not exist."}`))
	})
	_, err := c.GetRouterRoutingLegs(7, 8, RouterRoutingLegsOptions{LegID: "tunnel:99"})
	if !IsV3NotFound(err) {
		t.Fatalf("err = %v, want IsV3NotFound", err)
	}
}

func TestRouterSummaryCoordinatesAsStringsOrNumbers(t *testing.T) {
	for _, body := range []string{`"45.52"`, `45.52`} {
		var c RouterCoordinate
		if err := json.Unmarshal([]byte(body), &c); err != nil || float64(c) != 45.52 {
			t.Fatalf("%s: got %v, %v", body, c, err)
		}
	}
}
