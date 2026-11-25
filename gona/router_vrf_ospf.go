package gona

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strconv"
)

// RouterVRFOSPF is a VRF's OSPF configuration.
type RouterVRFOSPF struct {
	Enabled bool `json:"enabled"`
	// OSPFRouterID is omitted when nil.
	OSPFRouterID *string                  `json:"ospfRouterId,omitempty"`
	Areas        []RouterVRFOSPFArea      `json:"areas"`
	Interfaces   []RouterVRFOSPFInterface `json:"interfaces"`
}

type RouterVRFOSPFArea struct {
	AreaID   RouterVRFOSPFAreaID    `json:"areaId"`
	Networks []RouterVRFOSPFNetwork `json:"networks"`
}

type RouterVRFOSPFNetwork struct {
	Network     RouterVRFOSPFCIDR `json:"network"`
	Name        *string           `json:"name,omitempty"`
	Description *string           `json:"description,omitempty"`
}

// RouterVRFOSPFInterface puts an interface or a tunnel in an area. Exactly one
// of InterfaceID and TunnelID is set.
type RouterVRFOSPFInterface struct {
	Area        RouterVRFOSPFAreaID `json:"area"`
	Type        string              `json:"type"`
	Cost        int                 `json:"cost"`
	Hello       int                 `json:"hello"`
	Dead        int                 `json:"dead"`
	Passive     bool                `json:"passive"`
	InterfaceID *int                `json:"interfaceId,omitempty"`
	TunnelID    *int                `json:"tunnelId,omitempty"`
}

type UpdateRouterVRFOSPFRequest = RouterVRFOSPF

// RouterVRFOSPFAreaID is an OSPF area ID: a decimal number or a dotted quad.
// A canonical decimal is sent as a JSON number and anything else as a string.
// It decodes from either.
type RouterVRFOSPFAreaID string

func (a RouterVRFOSPFAreaID) MarshalJSON() ([]byte, error) {
	s := string(a)
	if n, err := strconv.ParseUint(s, 10, 64); err == nil && strconv.FormatUint(n, 10) == s {
		return []byte(s), nil
	}
	return json.Marshal(s)
}

func (a *RouterVRFOSPFAreaID) UnmarshalJSON(data []byte) error {
	data = bytes.TrimSpace(data)
	if len(data) > 0 && data[0] == '"' {
		var s string
		if err := json.Unmarshal(data, &s); err != nil {
			return err
		}
		*a = RouterVRFOSPFAreaID(s)
		return nil
	}

	var n json.Number
	if err := json.Unmarshal(data, &n); err != nil {
		return fmt.Errorf("OSPF area ID %s is neither a number nor a string", data)
	}
	*a = RouterVRFOSPFAreaID(n.String())
	return nil
}

// RouterVRFOSPFCIDR is an area network in CIDR notation. It is sent as a
// string and decodes from a string or from an object's cidr field.
type RouterVRFOSPFCIDR string

func (n *RouterVRFOSPFCIDR) UnmarshalJSON(data []byte) error {
	data = bytes.TrimSpace(data)
	if len(data) > 0 && data[0] == '"' {
		var s string
		if err := json.Unmarshal(data, &s); err != nil {
			return err
		}
		*n = RouterVRFOSPFCIDR(s)
		return nil
	}

	var parsed struct {
		CIDR string `json:"cidr"`
	}
	if err := json.Unmarshal(data, &parsed); err != nil {
		return fmt.Errorf("OSPF network %s is neither a string nor a CIDR object: %w", data, err)
	}
	*n = RouterVRFOSPFCIDR(parsed.CIDR)
	return nil
}

func (c *V3Client) GetRouterVRFOSPF(routerID int, vrfID int) (*RouterVRFOSPF, error) {
	path := fmt.Sprintf("/cloud-routing/routers/%d/config/vrfs/%d/ospf", routerID, vrfID)

	resp, err := c.get(path)
	if err != nil {
		return nil, fmt.Errorf("failed to get OSPF config for VRF %d on router %d: %w", vrfID, routerID, err)
	}

	var ospf RouterVRFOSPF
	if err := json.Unmarshal(resp.Data, &ospf); err != nil {
		return nil, fmt.Errorf("failed to unmarshal OSPF config response: %w", err)
	}

	return &ospf, nil
}

// UpdateRouterVRFOSPF replaces the VRF's whole OSPF configuration. Nil lists
// are sent as [].
func (c *V3Client) UpdateRouterVRFOSPF(routerID int, vrfID int, req UpdateRouterVRFOSPFRequest) error {
	path := fmt.Sprintf("/cloud-routing/routers/%d/config/vrfs/%d/ospf", routerID, vrfID)

	body := req
	body.Areas = make([]RouterVRFOSPFArea, len(req.Areas))
	for i, area := range req.Areas {
		if area.Networks == nil {
			area.Networks = []RouterVRFOSPFNetwork{}
		}
		body.Areas[i] = area
	}
	if body.Interfaces == nil {
		body.Interfaces = []RouterVRFOSPFInterface{}
	}

	if _, err := c.put(path, body); err != nil {
		return fmt.Errorf("failed to update OSPF config for VRF %d on router %d: %w", vrfID, routerID, err)
	}

	return nil
}

// DeleteRouterVRFOSPF removes the VRF's OSPF configuration from the router.
func (c *V3Client) DeleteRouterVRFOSPF(routerID int, vrfID int) error {
	path := fmt.Sprintf("/cloud-routing/routers/%d/config/vrfs/%d/ospf", routerID, vrfID)

	if _, err := c.del(path); err != nil {
		return fmt.Errorf("failed to delete OSPF config for VRF %d on router %d: %w", vrfID, routerID, err)
	}

	return nil
}
