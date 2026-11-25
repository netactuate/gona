package gona

import (
	"encoding/json"
	"fmt"
)

// RouterVRFVRRPGroup is one row of a VRF's VRRP group list. Authentication is
// "********" when a password is set and nil otherwise.
type RouterVRFVRRPGroup struct {
	VRRPGroupID              int      `json:"vrrpGroupId"`
	Name                     *string  `json:"name"`
	InterfaceID              int      `json:"interfaceId"`
	VRID                     int      `json:"vrid"`
	Priority                 int      `json:"priority"`
	VirtualAddresses         []string `json:"virtualAddresses"`
	Preempt                  bool     `json:"preempt"`
	AdvertiseIntervalSeconds int      `json:"advertiseIntervalSeconds"`
	Authentication           *string  `json:"authentication"`
}

// CreateRouterVRFVRRPGroupRequest is the whole group, for create and update.
// Leaving Authentication out removes the password.
type CreateRouterVRFVRRPGroupRequest struct {
	Name                     string   `json:"name"`
	InterfaceID              int      `json:"interfaceId"`
	VRID                     int      `json:"vrid"`
	Priority                 int      `json:"priority"`
	VirtualAddresses         []string `json:"virtualAddresses"`
	Preempt                  bool     `json:"preempt"`
	AdvertiseIntervalSeconds int      `json:"advertiseIntervalSeconds"`
	Authentication           *string  `json:"authentication,omitempty"`
}

type UpdateRouterVRFVRRPGroupRequest = CreateRouterVRFVRRPGroupRequest

type CreateRouterVRFVRRPGroupResponse struct {
	VRRPGroupID int `json:"vrrpGroupId"`
}

// ListRouterVRFVRRPGroups lists the VRF's VRRP groups.
func (c *V3Client) ListRouterVRFVRRPGroups(routerID, vrfID int) ([]RouterVRFVRRPGroup, error) {
	path := fmt.Sprintf("/cloud-routing/routers/%d/config/vrfs/%d/vrrp-groups", routerID, vrfID)

	resp, err := c.get(path)
	if err != nil {
		return nil, fmt.Errorf("failed to list VRRP groups for router %d VRF %d: %w", routerID, vrfID, err)
	}

	var groups []RouterVRFVRRPGroup
	if err := json.Unmarshal(resp.Data, &groups); err != nil {
		return nil, fmt.Errorf("failed to unmarshal VRRP groups: %w", err)
	}

	return groups, nil
}

// GetRouterVRFVRRPGroup finds a group in the list. A missing id is reported
// as a V3NotFoundError.
func (c *V3Client) GetRouterVRFVRRPGroup(routerID, vrfID, vrrpGroupID int) (*RouterVRFVRRPGroup, error) {
	groups, err := c.ListRouterVRFVRRPGroups(routerID, vrfID)
	if err != nil {
		return nil, err
	}

	for _, group := range groups {
		if group.VRRPGroupID == vrrpGroupID {
			return &group, nil
		}
	}

	return nil, &V3NotFoundError{StatusCode: 404, Body: fmt.Sprintf("VRRP group %d not found in router %d VRF %d", vrrpGroupID, routerID, vrfID)}
}

func (c *V3Client) CreateRouterVRFVRRPGroup(routerID, vrfID int, req CreateRouterVRFVRRPGroupRequest) (*CreateRouterVRFVRRPGroupResponse, error) {
	path := fmt.Sprintf("/cloud-routing/routers/%d/config/vrfs/%d/vrrp-groups", routerID, vrfID)

	resp, err := c.post(path, req)
	if err != nil {
		return nil, fmt.Errorf("failed to create VRRP group for router %d VRF %d: %w", routerID, vrfID, err)
	}

	var createResp CreateRouterVRFVRRPGroupResponse
	if err := json.Unmarshal(resp.Data, &createResp); err != nil {
		return nil, fmt.Errorf("failed to unmarshal create VRRP group response: %w", err)
	}

	return &createResp, nil
}

// UpdateRouterVRFVRRPGroup replaces the whole group.
func (c *V3Client) UpdateRouterVRFVRRPGroup(routerID, vrfID, vrrpGroupID int, req UpdateRouterVRFVRRPGroupRequest) error {
	path := fmt.Sprintf("/cloud-routing/routers/%d/config/vrfs/%d/vrrp-groups/%d", routerID, vrfID, vrrpGroupID)

	if _, err := c.put(path, req); err != nil {
		return fmt.Errorf("failed to update VRRP group %d for router %d VRF %d: %w", vrrpGroupID, routerID, vrfID, err)
	}

	return nil
}

func (c *V3Client) DeleteRouterVRFVRRPGroup(routerID, vrfID, vrrpGroupID int) error {
	path := fmt.Sprintf("/cloud-routing/routers/%d/config/vrfs/%d/vrrp-groups/%d", routerID, vrfID, vrrpGroupID)

	if _, err := c.del(path); err != nil {
		return fmt.Errorf("failed to delete VRRP group %d for router %d VRF %d: %w", vrrpGroupID, routerID, vrfID, err)
	}

	return nil
}
