package gona

import (
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"
	"strings"
)

// RouterConstants holds the labels and text templates for the codes in cloud
// router responses, such as a leg's kind or a summary's basisCode.
type RouterConstants struct {
	Labels struct {
		ConnectionKinds map[string]string `json:"connectionKinds"`
		ConfigState     map[string]string `json:"configState"`
		LegKind         map[string]string `json:"legKind"`
		OwnedBy         map[string]string `json:"ownedBy"`
	} `json:"labels"`
	Templates struct {
		Basis    map[string]string `json:"basis"`
		Evidence map[string]string `json:"evidence"`
		Tooltip  map[string]string `json:"tooltip"`
	} `json:"templates"`
	Fallbacks map[string]string `json:"fallbacks"`
}

// RouterHealthBasis is one health check of a router summary. State is measured,
// finding, not_instrumented or not_applicable; BasisCode keys a template in
// RouterConstants.Templates.Basis.
type RouterHealthBasis struct {
	State       string          `json:"state"`
	BasisCode   string          `json:"basisCode"`
	BasisParams json.RawMessage `json:"basisParams,omitempty"`
}

// RouterMeshMembership is a router's membership of a magic mesh. ConfigState is
// converged, converging or unknown.
type RouterMeshMembership struct {
	MeshID      int     `json:"meshId"`
	Name        *string `json:"name"`
	RouterID    int     `json:"routerId"`
	RouterName  string  `json:"routerName"`
	Pop         *string `json:"pop"`
	ConfigState string  `json:"configState"`
	Address     *string `json:"address"`
}

// RouterSummary is one row of the router summary. The counts and
// BGP.Established are nil when unknown.
type RouterSummary struct {
	RouterID         int     `json:"routerId"`
	Name             string  `json:"name"`
	Description      *string `json:"description"`
	Status           string  `json:"status"`
	IPv4Address      *string `json:"ipv4Address"`
	HasDefaultVRF    bool    `json:"hasDefaultVrf"`
	MeshID           *int    `json:"meshId"`
	CanJoinMagicMesh bool    `json:"canJoinMagicMesh"`
	Location         struct {
		ID        int               `json:"id"`
		Name      string            `json:"name"`
		Flag      string            `json:"flag"`
		Latitude  *RouterCoordinate `json:"latitude"`
		Longitude *RouterCoordinate `json:"longitude"`
	} `json:"location"`
	Dates struct {
		Ready   *string `json:"ready"`
		Created *string `json:"created"`
	} `json:"dates"`
	ConnectionKinds *struct {
		Attachments int `json:"attachments"`
		GRE         int `json:"gre"`
		IPSec       int `json:"ipsec"`
		BGP         int `json:"bgp"`
		Static      int `json:"static"`
		Wireguard   int `json:"wireguard"`
		Mesh        int `json:"mesh"`
	} `json:"connectionKinds"`
	Meshes   []RouterMeshMembership `json:"meshes"`
	VRFCount *int                   `json:"vrfCount"`
	Legs     *struct {
		Total int `json:"total"`
	} `json:"legs"`
	BGP struct {
		Configured  *int `json:"configured"`
		Established *int `json:"established"`
	} `json:"bgp"`
	Changed *string `json:"changed"`
	Health  struct {
		Reach   RouterHealthBasis `json:"reach"`
		Config  RouterHealthBasis `json:"config"`
		BGP     RouterHealthBasis `json:"bgp"`
		Tunnels RouterHealthBasis `json:"tunnels"`
		Attach  RouterHealthBasis `json:"attach"`
	} `json:"health"`
	Meta struct {
		Degraded bool   `json:"degraded"`
		Live     string `json:"live"`
	} `json:"meta"`
}

// RouterAttachableTarget is a VLAN a router can attach to.
type RouterAttachableTarget struct {
	CustomerVLANID int     `json:"customerVlanId"`
	Name           *string `json:"name"`
	VLANTag        int     `json:"vlanTag"`
}

type RouterAttachableTargetKind struct {
	Available bool                     `json:"available"`
	Targets   []RouterAttachableTarget `json:"targets"`
}

// RouterAttachableTargets lists the account's VLANs at the router's location.
type RouterAttachableTargets struct {
	VLAN         RouterAttachableTargetKind `json:"vlan"`
	PhysicalPort RouterAttachableTargetKind `json:"physical-port"`
	VPC          RouterAttachableTargetKind `json:"vpc"`
	MeshEndpoint RouterAttachableTargetKind `json:"mesh-endpoint"`
}

// RouterDeleteImpactObject is a tunnel, IPsec peer, WireGuard link or a
// dependent of one on another router.
type RouterDeleteImpactObject struct {
	Kind  string                `json:"kind"`
	ID    RouterLinkDependentID `json:"id"`
	Name  *string               `json:"name"`
	Label string                `json:"label"`
}

type RouterDeleteImpactRemote struct {
	RouterID int                        `json:"routerId"`
	Name     *string                    `json:"name"`
	Label    string                     `json:"label"`
	Objects  []RouterDeleteImpactObject `json:"objects"`
}

// RouterDeleteImpact lists the links on the account's other routers that point
// at this router, and what uses them.
type RouterDeleteImpact struct {
	RemoteHalves []RouterDeleteImpactRemote `json:"remoteHalves"`
}

// RouterEvent is one entry of a router's history. SubjectKind names the object,
// such as interfaceId, and is empty for router-level events.
type RouterEvent struct {
	EventID       int                   `json:"eventId"`
	OccurredOn    string                `json:"occurredOn"`
	Type          string                `json:"type"`
	Severity      string                `json:"severity"`
	SubjectKind   *string               `json:"subjectKind"`
	SubjectID     RouterLinkDependentID `json:"subjectId"`
	VRFID         *int                  `json:"vrfId"`
	Summary       string                `json:"summary"`
	ConfigVersion *int                  `json:"configVersion"`
}

// RouterMeshImpact is what joining a magic mesh would do to the router's
// default VRF BGP. Reason is set when Allowed is false.
type RouterMeshImpact struct {
	Allowed        bool   `json:"allowed"`
	Reason         string `json:"reason,omitempty"`
	CurrentASN     *int64 `json:"currentAsn"`
	MeshASN        int64  `json:"meshAsn"`
	RouterIDChange struct {
		From *string `json:"from"`
		To   *string `json:"to"`
	} `json:"routerIdChange"`
	CustomerNeighbors  int  `json:"customerNeighbors"`
	RedistributeStatic bool `json:"redistributeStatic"`
}

// RouterPeerCandidate is another router of the account in the same location,
// with its interface addresses.
type RouterPeerCandidate struct {
	RouterID    int      `json:"routerId"`
	Name        string   `json:"name"`
	IPv4Address *string  `json:"ipv4Address"`
	Addresses   []string `json:"addresses"`
}

// SaveRouterConfigResponse carries the router version that will be saved to disk.
type SaveRouterConfigResponse struct {
	RouterID int `json:"routerId"`
	Version  int `json:"version"`
}

// RouterFirewallRuleCounter is one rule's live counters. Rule is the rule
// number or "default".
type RouterFirewallRuleCounter struct {
	Rule     RouterLinkDependentID `json:"rule"`
	Action   string                `json:"action"`
	Protocol string                `json:"protocol"`
	Packets  int64                 `json:"packets"`
	Bytes    int64                 `json:"bytes"`
}

// RouterFirewallChainCounters is one ruleset as the router reports it. RulesetID
// and Name are set only for customer rulesets (cst<id>).
type RouterFirewallChainCounters struct {
	Family    string                      `json:"family"`
	Chain     string                      `json:"chain"`
	Ruleset   string                      `json:"ruleset"`
	RulesetID *int                        `json:"rulesetId"`
	Name      *string                     `json:"name"`
	Rules     []RouterFirewallRuleCounter `json:"rules"`
}

// RouterFirewallCounters are the router's live firewall counters. Partial is
// true when some counters are missing.
type RouterFirewallCounters struct {
	Data    []RouterFirewallChainCounters `json:"data"`
	Partial bool                          `json:"partial"`
}

// RouterIPSecPeerState is one IPsec peer's live SA state.
type RouterIPSecPeerState struct {
	IPSecPeerID  int    `json:"ipSecPeerId"`
	State        string `json:"state"`
	InitiatorSPI string `json:"initiator-spi"`
	ResponderSPI string `json:"responder-spi"`
}

// RouterFreshness says when a source was read. State is current, unreachable or
// not_instrumented.
type RouterFreshness struct {
	ReadAt *string `json:"readAt"`
	State  string  `json:"state"`
	Stale  bool    `json:"stale,omitempty"`
}

// RouterRoutingLeg is one connection of a VRF with its live state. Live.State
// is measured, finding, not_instrumented or unavailable.
type RouterRoutingLeg struct {
	LegID string `json:"legId"`
	Kind  string `json:"kind"`
	Near  struct {
		Label       string                `json:"label"`
		Detail      string                `json:"detail"`
		InterfaceID RouterLinkDependentID `json:"interfaceId"`
		DeviceName  *string               `json:"deviceName"`
		OwnedBy     string                `json:"ownedBy"`
	} `json:"near"`
	Far struct {
		Label   string  `json:"label"`
		Detail  string  `json:"detail"`
		Address *string `json:"address"`
		Via     *string `json:"via"`
		ASN     *int64  `json:"asn"`
	} `json:"far"`
	Config struct {
		ObjectID  RouterLinkDependentID `json:"objectId"`
		Endpoint  string                `json:"endpoint"`
		AdminDown bool                  `json:"adminDown"`
	} `json:"config"`
	Live struct {
		State        string  `json:"state"`
		SessionState *string `json:"sessionState"`
		EvidenceCode *string `json:"evidenceCode"`
		Since        *string `json:"since"`
		Prefixes     *struct {
			Received *int `json:"received"`
			Sent     *int `json:"sent"`
		} `json:"prefixes"`
	} `json:"live"`
	// Underlying is set on bgp-neighbor legs.
	Underlying *struct {
		Kind  string                `json:"kind"`
		ID    RouterLinkDependentID `json:"id"`
		Name  *string               `json:"name"`
		State *string               `json:"state"`
	} `json:"underlying"`
	Freshness struct {
		ConfigReadAt *string `json:"configReadAt"`
		LiveReadAt   *string `json:"liveReadAt"`
	} `json:"freshness"`
}

// RouterRoutingLegsMeta summarizes the legs. Health.State is up, partial, down,
// unknown or none. Freshness is keyed by API path.
type RouterRoutingLegsMeta struct {
	Freshness map[string]RouterFreshness `json:"freshness"`
	Window    string                     `json:"window"`
	Health    struct {
		State      string `json:"state"`
		Down       int    `json:"down"`
		Unmeasured int    `json:"unmeasured"`
	} `json:"health"`
	RouterName      *string `json:"routerName"`
	LiveUnreachable bool    `json:"liveUnreachable"`
}

type RouterRoutingLegs struct {
	Legs []RouterRoutingLeg
	Meta RouterRoutingLegsMeta
}

// RouterRoutingLegsOptions narrow a legs read. NoLive skips live state. LegID
// ("kind:id") returns one leg. Window is 1h or 24h.
type RouterRoutingLegsOptions struct {
	NoLive bool
	LegID  string
	Window string
}

// RouterRoutingLiveView is one live routing view. Data's shape depends on the
// view. State and Reason are set when the view could not be read.
type RouterRoutingLiveView struct {
	Name      string          `json:"name"`
	IPVersion int             `json:"ipVersion"`
	State     string          `json:"state,omitempty"`
	Reason    string          `json:"reason,omitempty"`
	Data      json.RawMessage `json:"data"`
}

// RouterRoutingLive is the live routing views, routing overview and IPsec peer
// state of a VRF. A source that didn't answer is nil. Stale is true when the
// result is from an earlier read.
type RouterRoutingLive struct {
	Routing  []RouterRoutingLiveView
	Overview json.RawMessage
	IPSec    []RouterIPSecPeerState
	ReadAt   string
	Stale    bool

	Freshness map[string]RouterFreshness
}

// RouterShowRequest runs one allowlisted FRR show command in a VRF: bgp-summary,
// bgp-neighbor (Neighbor required), route (optional Address), route-summary,
// interface-brief, ospf-neighbor or ospf-interface.
type RouterShowRequest struct {
	Command  string `json:"command"`
	Address  string `json:"address,omitempty"`
	Neighbor string `json:"neighbor,omitempty"`
}

// RouterShowResponse is the command's JSON output.
type RouterShowResponse struct {
	Command string          `json:"command"`
	Output  json.RawMessage `json:"output"`
	ReadAt  string          `json:"readAt"`
}

// GetRouterConstants returns the labels and templates for cloud router codes.
func (c *V3Client) GetRouterConstants() (*RouterConstants, error) {
	resp, err := c.get("/cloud-routing/constants")
	if err != nil {
		return nil, fmt.Errorf("failed to get cloud router constants: %w", err)
	}

	var constants RouterConstants
	if err := json.Unmarshal(resp.Data, &constants); err != nil {
		return nil, fmt.Errorf("failed to unmarshal cloud router constants: %w", err)
	}

	return &constants, nil
}

// maxRouterSummaryIDs is the most IDs GetRouterSummaries accepts.
const maxRouterSummaryIDs = 100

// GetRouterSummaries returns the summary of 1 to 100 routers, in creation
// order. An ID not on the account is an IsV3NotFound error.
func (c *V3Client) GetRouterSummaries(routerIDs []int) ([]RouterSummary, error) {
	if len(routerIDs) == 0 {
		return nil, fmt.Errorf("router summaries need at least one router ID")
	}
	if len(routerIDs) > maxRouterSummaryIDs {
		return nil, fmt.Errorf("router summaries take at most %d router IDs, got %d", maxRouterSummaryIDs, len(routerIDs))
	}
	ids := make([]string, len(routerIDs))
	for i, id := range routerIDs {
		ids[i] = strconv.Itoa(id)
	}
	query := url.Values{"ids": {strings.Join(ids, ",")}, "limit": {strconv.Itoa(maxRouterSummaryIDs)}}

	resp, err := c.get("/cloud-routing/routers/summary?" + query.Encode())
	if err != nil {
		return nil, fmt.Errorf("failed to get summaries for routers %s: %w", strings.Join(ids, ","), err)
	}

	var summaries []RouterSummary
	if err := json.Unmarshal(resp.Data, &summaries); err != nil {
		return nil, fmt.Errorf("failed to unmarshal router summaries: %w", err)
	}

	return summaries, nil
}

// GetRouterAttachableTargets returns the account's VLANs at the router's location.
func (c *V3Client) GetRouterAttachableTargets(routerID int) (*RouterAttachableTargets, error) {
	path := fmt.Sprintf("/cloud-routing/routers/%d/attachable-targets", routerID)

	resp, err := c.get(path)
	if err != nil {
		return nil, fmt.Errorf("failed to get attachable targets for router %d: %w", routerID, err)
	}

	var targets RouterAttachableTargets
	if err := json.Unmarshal(resp.Data, &targets); err != nil {
		return nil, fmt.Errorf("failed to unmarshal attachable targets: %w", err)
	}

	return &targets, nil
}

// GetRouterDeleteImpact returns the links on the account's other routers that
// point at this router.
func (c *V3Client) GetRouterDeleteImpact(routerID int) (*RouterDeleteImpact, error) {
	path := fmt.Sprintf("/cloud-routing/routers/%d/delete-impact", routerID)

	resp, err := c.get(path)
	if err != nil {
		return nil, fmt.Errorf("failed to get delete impact for router %d: %w", routerID, err)
	}

	var impact RouterDeleteImpact
	if err := json.Unmarshal(resp.Data, &impact); err != nil {
		return nil, fmt.Errorf("failed to unmarshal router delete impact: %w", err)
	}

	return &impact, nil
}

// ListRouterEvents returns a router's history, newest first. limit (1-200, API
// default 50) and before (only events below that ID) are sent only when greater than zero.
func (c *V3Client) ListRouterEvents(routerID, limit, before int) ([]RouterEvent, error) {
	path := fmt.Sprintf("/cloud-routing/routers/%d/events", routerID)
	query := url.Values{}
	if limit > 0 {
		query.Set("limit", strconv.Itoa(limit))
	}
	if before > 0 {
		query.Set("before", strconv.Itoa(before))
	}
	if len(query) > 0 {
		path += "?" + query.Encode()
	}

	resp, err := c.get(path)
	if err != nil {
		return nil, fmt.Errorf("failed to list events for router %d: %w", routerID, err)
	}

	var events []RouterEvent
	if err := json.Unmarshal(resp.Data, &events); err != nil {
		return nil, fmt.Errorf("failed to unmarshal router events: %w", err)
	}

	return events, nil
}

// ListRouterMeshes returns the magic meshes a router belongs to.
func (c *V3Client) ListRouterMeshes(routerID int) ([]RouterMeshMembership, error) {
	path := fmt.Sprintf("/cloud-routing/routers/%d/meshes", routerID)

	resp, err := c.get(path)
	if err != nil {
		return nil, fmt.Errorf("failed to list meshes for router %d: %w", routerID, err)
	}

	var meshes []RouterMeshMembership
	if err := json.Unmarshal(resp.Data, &meshes); err != nil {
		return nil, fmt.Errorf("failed to unmarshal router meshes: %w", err)
	}

	return meshes, nil
}

// GetRouterMeshImpact returns what joining a magic mesh would do to the router's BGP.
func (c *V3Client) GetRouterMeshImpact(routerID int) (*RouterMeshImpact, error) {
	path := fmt.Sprintf("/cloud-routing/routers/%d/mesh-impact", routerID)

	resp, err := c.get(path)
	if err != nil {
		return nil, fmt.Errorf("failed to get mesh impact for router %d: %w", routerID, err)
	}

	var impact RouterMeshImpact
	if err := json.Unmarshal(resp.Data, &impact); err != nil {
		return nil, fmt.Errorf("failed to unmarshal router mesh impact: %w", err)
	}

	return &impact, nil
}

// ListRouterPeerCandidates returns the account's other routers in the router's location.
func (c *V3Client) ListRouterPeerCandidates(routerID int) ([]RouterPeerCandidate, error) {
	path := fmt.Sprintf("/cloud-routing/routers/%d/peer-candidates", routerID)

	resp, err := c.get(path)
	if err != nil {
		return nil, fmt.Errorf("failed to list peer candidates for router %d: %w", routerID, err)
	}

	var candidates []RouterPeerCandidate
	if err := json.Unmarshal(resp.Data, &candidates); err != nil {
		return nil, fmt.Errorf("failed to unmarshal router peer candidates: %w", err)
	}

	return candidates, nil
}

// SaveRouterConfig asks for the router's configuration to be saved to disk.
func (c *V3Client) SaveRouterConfig(routerID int) (*SaveRouterConfigResponse, error) {
	path := fmt.Sprintf("/cloud-routing/routers/%d/config/save", routerID)

	resp, err := c.post(path, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to save config for router %d: %w", routerID, err)
	}

	var saveResp SaveRouterConfigResponse
	if err := json.Unmarshal(resp.Data, &saveResp); err != nil {
		return nil, fmt.Errorf("failed to unmarshal save config response: %w", err)
	}

	return &saveResp, nil
}

// GetRouterFirewallCounters returns the router's live firewall rule counters.
func (c *V3Client) GetRouterFirewallCounters(routerID int) (*RouterFirewallCounters, error) {
	path := fmt.Sprintf("/cloud-routing/routers/%d/view/firewall", routerID)

	resp, err := c.get(path)
	if err != nil {
		return nil, fmt.Errorf("failed to get firewall counters for router %d: %w", routerID, err)
	}

	var counters RouterFirewallCounters
	if err := json.Unmarshal(resp.Data, &counters); err != nil {
		return nil, fmt.Errorf("failed to unmarshal firewall counters: %w", err)
	}

	return &counters, nil
}

// GetRouterIPSecPeerStates returns the live state of the router's IPsec peers.
func (c *V3Client) GetRouterIPSecPeerStates(routerID int) ([]RouterIPSecPeerState, error) {
	path := fmt.Sprintf("/cloud-routing/routers/%d/view/ipSec/peers", routerID)

	resp, err := c.get(path)
	if err != nil {
		return nil, fmt.Errorf("failed to get IPsec peer state for router %d: %w", routerID, err)
	}

	var states struct {
		Peers []RouterIPSecPeerState `json:"peers"`
	}
	if err := json.Unmarshal(resp.Data, &states); err != nil {
		return nil, fmt.Errorf("failed to unmarshal IPsec peer state: %w", err)
	}

	return states.Peers, nil
}

// GetRouterRoutingLegs returns every connection of a VRF as a leg.
func (c *V3Client) GetRouterRoutingLegs(routerID, vrfID int, opts RouterRoutingLegsOptions) (*RouterRoutingLegs, error) {
	path := fmt.Sprintf("/cloud-routing/routers/%d/view/routing/%d/legs", routerID, vrfID)
	query := url.Values{}
	if opts.NoLive {
		query.Set("live", "false")
	}
	if opts.LegID != "" {
		query.Set("legId", opts.LegID)
	}
	if opts.Window != "" {
		query.Set("window", opts.Window)
	}
	if len(query) > 0 {
		path += "?" + query.Encode()
	}

	resp, err := c.get(path)
	if err != nil {
		return nil, fmt.Errorf("failed to get legs for VRF %d on router %d: %w", vrfID, routerID, err)
	}

	var legs RouterRoutingLegs
	if err := json.Unmarshal(resp.Data, &legs.Legs); err != nil {
		return nil, fmt.Errorf("failed to unmarshal routing legs: %w", err)
	}
	if len(resp.Meta) > 0 {
		if err := json.Unmarshal(resp.Meta, &legs.Meta); err != nil {
			return nil, fmt.Errorf("failed to unmarshal routing legs meta: %w", err)
		}
	}

	return &legs, nil
}

// GetRouterRoutingLive returns the live routing views, overview and IPsec peer
// state of a VRF. views selects views by Name and IPVersion; none returns the
// default set.
func (c *V3Client) GetRouterRoutingLive(routerID, vrfID int, views []RouterRoutingViewSelector) (*RouterRoutingLive, error) {
	path := fmt.Sprintf("/cloud-routing/routers/%d/view/routing/%d/live", routerID, vrfID)
	if len(views) > 0 {
		names := make([]string, len(views))
		for i, view := range views {
			names[i] = fmt.Sprintf("%s:%d", view.Name, view.IPVersion)
		}
		path += "?" + url.Values{"views": {strings.Join(names, ",")}}.Encode()
	}

	resp, err := c.get(path)
	if err != nil {
		return nil, fmt.Errorf("failed to get live routing for VRF %d on router %d: %w", vrfID, routerID, err)
	}

	var value struct {
		Routing  []RouterRoutingLiveView `json:"routing"`
		Overview json.RawMessage         `json:"overview"`
		IPSec    *struct {
			Peers []RouterIPSecPeerState `json:"peers"`
		} `json:"ipsec"`
	}
	if err := json.Unmarshal(resp.Data, &value); err != nil {
		return nil, fmt.Errorf("failed to unmarshal live routing: %w", err)
	}
	var meta struct {
		ReadAt    string                     `json:"readAt"`
		Stale     bool                       `json:"stale"`
		Freshness map[string]RouterFreshness `json:"freshness"`
	}
	if len(resp.Meta) > 0 {
		if err := json.Unmarshal(resp.Meta, &meta); err != nil {
			return nil, fmt.Errorf("failed to unmarshal live routing meta: %w", err)
		}
	}

	live := &RouterRoutingLive{
		Routing:   value.Routing,
		ReadAt:    meta.ReadAt,
		Stale:     meta.Stale,
		Freshness: meta.Freshness,
	}
	if len(value.Overview) > 0 && string(value.Overview) != "null" {
		live.Overview = value.Overview
	}
	if value.IPSec != nil {
		live.IPSec = value.IPSec.Peers
	}

	return live, nil
}

// ShowRouterVRF runs one allowlisted read-only FRR show command in a VRF.
func (c *V3Client) ShowRouterVRF(routerID, vrfID int, req RouterShowRequest) (*RouterShowResponse, error) {
	path := fmt.Sprintf("/cloud-routing/routers/%d/view/show/%d", routerID, vrfID)

	resp, err := c.post(path, req)
	if err != nil {
		return nil, fmt.Errorf("failed to run %s in VRF %d on router %d: %w", req.Command, vrfID, routerID, err)
	}

	var show RouterShowResponse
	if err := json.Unmarshal(resp.Data, &show); err != nil {
		return nil, fmt.Errorf("failed to unmarshal show response: %w", err)
	}

	return &show, nil
}

// RouterCoordinate is a latitude or longitude, decoded from a number or a string.
type RouterCoordinate float64

func (r *RouterCoordinate) UnmarshalJSON(data []byte) error {
	v, err := strconv.ParseFloat(strings.Trim(string(data), `"`), 64)
	if err != nil {
		return fmt.Errorf("coordinate %s: %w", data, err)
	}
	*r = RouterCoordinate(v)
	return nil
}
