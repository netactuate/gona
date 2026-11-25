package gona

import (
	"encoding/json"
	"fmt"
)

// RouterVRFFirewallRuleset is one row of a VRF's firewall ruleset list. Rules
// are IPv4, sorted by number, with values as strings (protocol "6", port "80").
type RouterVRFFirewallRuleset struct {
	RulesetID     int                        `json:"rulesetId"`
	Name          *string                    `json:"name"`
	Description   *string                    `json:"description"`
	DefaultAction string                     `json:"defaultAction"`
	Rules         []RouterVRFFirewallRule    `json:"rules"`
	Bindings      []RouterVRFFirewallBinding `json:"bindings"`
}

// RouterVRFFirewallRule is a rule inside a ruleset. Optional fields are sent
// only when set; Log is sent only when true.
type RouterVRFFirewallRule struct {
	Number      int                     `json:"number"`
	Action      string                  `json:"action"`
	Protocol    string                  `json:"protocol,omitempty"`
	Source      *RouterVRFFirewallMatch `json:"source,omitempty"`
	Destination *RouterVRFFirewallMatch `json:"destination,omitempty"`
	State       []string                `json:"state,omitempty"`
	Log         bool                    `json:"log,omitempty"`
	Description string                  `json:"description,omitempty"`
}

// RouterVRFFirewallMatch is a rule's source or destination. Address is an
// IPv4 CIDR; Port is "N" or "N-M" and needs protocol tcp or udp.
type RouterVRFFirewallMatch struct {
	Address string `json:"address,omitempty"`
	Port    string `json:"port,omitempty"`
}

// CreateRouterVRFFirewallRulesetRequest is the whole ruleset, for create and
// update. Rules is sent as [] when empty. ConfirmDrop confirms a DefaultAction
// other than accept on a ruleset with bindings.
type CreateRouterVRFFirewallRulesetRequest struct {
	Name          string                  `json:"name"`
	Description   *string                 `json:"description,omitempty"`
	DefaultAction string                  `json:"defaultAction"`
	Rules         []RouterVRFFirewallRule `json:"rules"`
	ConfirmDrop   *bool                   `json:"confirmDrop,omitempty"`
}

type UpdateRouterVRFFirewallRulesetRequest = CreateRouterVRFFirewallRulesetRequest

type CreateRouterVRFFirewallRulesetResponse struct {
	RulesetID int `json:"rulesetId"`
}

// RouterVRFFirewallBinding attaches a ruleset to one direction of an
// interface or tunnel (exactly one of InterfaceID and TunnelID is set).
// Number and Chain locate the binding's rule.
type RouterVRFFirewallBinding struct {
	BindingID     int    `json:"bindingId"`
	RulesetID     int    `json:"rulesetId"`
	InterfaceID   *int   `json:"interfaceId"`
	TunnelID      *int   `json:"tunnelId"`
	Direction     string `json:"direction"`
	InterfaceName string `json:"interfaceName"`
	Number        int    `json:"number"`
	Chain         string `json:"chain"`
}

// CreateRouterVRFFirewallBindingRequest binds a ruleset. ConfirmDrop is
// required when the ruleset's default action isn't accept.
type CreateRouterVRFFirewallBindingRequest struct {
	RulesetID   int    `json:"rulesetId"`
	Direction   string `json:"direction"`
	InterfaceID *int   `json:"interfaceId,omitempty"`
	TunnelID    *int   `json:"tunnelId,omitempty"`
	ConfirmDrop *bool  `json:"confirmDrop,omitempty"`
}

type CreateRouterVRFFirewallBindingResponse struct {
	BindingID int `json:"bindingId"`
}

// ListRouterVRFFirewallRulesets lists the VRF's rulesets.
func (c *V3Client) ListRouterVRFFirewallRulesets(routerID, vrfID int) ([]RouterVRFFirewallRuleset, error) {
	path := fmt.Sprintf("/cloud-routing/routers/%d/config/vrfs/%d/firewall/rulesets", routerID, vrfID)

	resp, err := c.get(path)
	if err != nil {
		return nil, fmt.Errorf("failed to list firewall rulesets for router %d VRF %d: %w", routerID, vrfID, err)
	}

	var rulesets []RouterVRFFirewallRuleset
	if err := json.Unmarshal(resp.Data, &rulesets); err != nil {
		return nil, fmt.Errorf("failed to unmarshal firewall rulesets: %w", err)
	}

	return rulesets, nil
}

// GetRouterVRFFirewallRuleset finds a ruleset in the list. A missing id is
// reported as a V3NotFoundError.
func (c *V3Client) GetRouterVRFFirewallRuleset(routerID, vrfID, rulesetID int) (*RouterVRFFirewallRuleset, error) {
	rulesets, err := c.ListRouterVRFFirewallRulesets(routerID, vrfID)
	if err != nil {
		return nil, err
	}

	for _, ruleset := range rulesets {
		if ruleset.RulesetID == rulesetID {
			return &ruleset, nil
		}
	}

	return nil, &V3NotFoundError{StatusCode: 404, Body: fmt.Sprintf("firewall ruleset %d not found in router %d VRF %d", rulesetID, routerID, vrfID)}
}

func (c *V3Client) CreateRouterVRFFirewallRuleset(routerID, vrfID int, req CreateRouterVRFFirewallRulesetRequest) (*CreateRouterVRFFirewallRulesetResponse, error) {
	path := fmt.Sprintf("/cloud-routing/routers/%d/config/vrfs/%d/firewall/rulesets", routerID, vrfID)

	if req.Rules == nil {
		req.Rules = []RouterVRFFirewallRule{}
	}

	resp, err := c.post(path, req)
	if err != nil {
		return nil, fmt.Errorf("failed to create firewall ruleset for router %d VRF %d: %w", routerID, vrfID, err)
	}

	var createResp CreateRouterVRFFirewallRulesetResponse
	if err := json.Unmarshal(resp.Data, &createResp); err != nil {
		return nil, fmt.Errorf("failed to unmarshal create firewall ruleset response: %w", err)
	}

	return &createResp, nil
}

// UpdateRouterVRFFirewallRuleset replaces the whole ruleset.
func (c *V3Client) UpdateRouterVRFFirewallRuleset(routerID, vrfID, rulesetID int, req UpdateRouterVRFFirewallRulesetRequest) error {
	path := fmt.Sprintf("/cloud-routing/routers/%d/config/vrfs/%d/firewall/rulesets/%d", routerID, vrfID, rulesetID)

	if req.Rules == nil {
		req.Rules = []RouterVRFFirewallRule{}
	}

	if _, err := c.put(path, req); err != nil {
		return fmt.Errorf("failed to update firewall ruleset %d for router %d VRF %d: %w", rulesetID, routerID, vrfID, err)
	}

	return nil
}

// DeleteRouterVRFFirewallRuleset removes the ruleset.
func (c *V3Client) DeleteRouterVRFFirewallRuleset(routerID, vrfID, rulesetID int) error {
	path := fmt.Sprintf("/cloud-routing/routers/%d/config/vrfs/%d/firewall/rulesets/%d", routerID, vrfID, rulesetID)

	if _, err := c.del(path); err != nil {
		return fmt.Errorf("failed to delete firewall ruleset %d for router %d VRF %d: %w", rulesetID, routerID, vrfID, err)
	}

	return nil
}

// ListRouterVRFFirewallBindings lists the VRF's bindings.
func (c *V3Client) ListRouterVRFFirewallBindings(routerID, vrfID int) ([]RouterVRFFirewallBinding, error) {
	path := fmt.Sprintf("/cloud-routing/routers/%d/config/vrfs/%d/firewall/bindings", routerID, vrfID)

	resp, err := c.get(path)
	if err != nil {
		return nil, fmt.Errorf("failed to list firewall bindings for router %d VRF %d: %w", routerID, vrfID, err)
	}

	var bindings []RouterVRFFirewallBinding
	if err := json.Unmarshal(resp.Data, &bindings); err != nil {
		return nil, fmt.Errorf("failed to unmarshal firewall bindings: %w", err)
	}

	return bindings, nil
}

// GetRouterVRFFirewallBinding finds a binding in the list. A missing id is
// reported as a V3NotFoundError.
func (c *V3Client) GetRouterVRFFirewallBinding(routerID, vrfID, bindingID int) (*RouterVRFFirewallBinding, error) {
	bindings, err := c.ListRouterVRFFirewallBindings(routerID, vrfID)
	if err != nil {
		return nil, err
	}

	for _, binding := range bindings {
		if binding.BindingID == bindingID {
			return &binding, nil
		}
	}

	return nil, &V3NotFoundError{StatusCode: 404, Body: fmt.Sprintf("firewall binding %d not found in router %d VRF %d", bindingID, routerID, vrfID)}
}

func (c *V3Client) CreateRouterVRFFirewallBinding(routerID, vrfID int, req CreateRouterVRFFirewallBindingRequest) (*CreateRouterVRFFirewallBindingResponse, error) {
	path := fmt.Sprintf("/cloud-routing/routers/%d/config/vrfs/%d/firewall/bindings", routerID, vrfID)

	resp, err := c.post(path, req)
	if err != nil {
		return nil, fmt.Errorf("failed to create firewall binding for router %d VRF %d: %w", routerID, vrfID, err)
	}

	var createResp CreateRouterVRFFirewallBindingResponse
	if err := json.Unmarshal(resp.Data, &createResp); err != nil {
		return nil, fmt.Errorf("failed to unmarshal create firewall binding response: %w", err)
	}

	return &createResp, nil
}

func (c *V3Client) DeleteRouterVRFFirewallBinding(routerID, vrfID, bindingID int) error {
	path := fmt.Sprintf("/cloud-routing/routers/%d/config/vrfs/%d/firewall/bindings/%d", routerID, vrfID, bindingID)

	if _, err := c.del(path); err != nil {
		return fmt.Errorf("failed to delete firewall binding %d for router %d VRF %d: %w", bindingID, routerID, vrfID, err)
	}

	return nil
}
