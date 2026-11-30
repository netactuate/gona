package gona

import (
	"encoding/json"
	"fmt"
	"strings"
)

// RouterLinkDependentID is a dependent's ID as text, decoded from a number, a
// string or null.
type RouterLinkDependentID string

func (i *RouterLinkDependentID) UnmarshalJSON(data []byte) error {
	s := strings.TrimSpace(string(data))
	if s == "null" {
		*i = ""
		return nil
	}
	*i = RouterLinkDependentID(strings.Trim(s, `"`))
	return nil
}

// RouterLinkDependent is one BGP neighbor, static route or NAT rule that uses a link.
type RouterLinkDependent struct {
	ID      RouterLinkDependentID `json:"id"`
	Address string                `json:"address,omitempty"`
	Network string                `json:"network,omitempty"`
	Kind    string                `json:"kind,omitempty"`
	Name    *string               `json:"name,omitempty"`
	Label   string                `json:"label"`
}

// RouterLinkDependents lists what uses a link.
type RouterLinkDependents struct {
	BGPNeighbors []RouterLinkDependent `json:"bgpNeighbors"`
	StaticRoutes []RouterLinkDependent `json:"staticRoutes"`
	NATRules     []RouterLinkDependent `json:"natRules"`
}

// RouterLinkDeleteImpact lists what uses a tunnel, IPsec peer or interface
// (Dependents) and the config that blocks its delete (BlockedBy).
type RouterLinkDeleteImpact struct {
	Dependents RouterLinkDependents `json:"dependents"`
	BlockedBy  []string             `json:"blockedBy"`
}

// All returns every dependent, neighbors first.
func (d RouterLinkDependents) All() []RouterLinkDependent {
	all := make([]RouterLinkDependent, 0, len(d.BGPNeighbors)+len(d.StaticRoutes)+len(d.NATRules))
	all = append(all, d.BGPNeighbors...)
	all = append(all, d.StaticRoutes...)
	return append(all, d.NATRules...)
}

// Empty reports whether nothing would stop the delete.
func (i *RouterLinkDeleteImpact) Empty() bool {
	return len(i.Dependents.All()) == 0 && len(i.BlockedBy) == 0
}

func (c *V3Client) getRouterLinkDeleteImpact(path, what string) (*RouterLinkDeleteImpact, error) {
	resp, err := c.get(path)
	if err != nil {
		return nil, fmt.Errorf("failed to get delete impact for %s: %w", what, err)
	}

	var impact RouterLinkDeleteImpact
	if err := json.Unmarshal(resp.Data, &impact); err != nil {
		return nil, fmt.Errorf("failed to unmarshal delete impact response: %w", err)
	}

	return &impact, nil
}

// GetRouterVRFTunnelDeleteImpact returns what uses a tunnel.
func (c *V3Client) GetRouterVRFTunnelDeleteImpact(routerID, vrfID, tunnelID int) (*RouterLinkDeleteImpact, error) {
	path := fmt.Sprintf("/cloud-routing/routers/%d/config/vrfs/%d/tunnels/%d/delete-impact", routerID, vrfID, tunnelID)
	return c.getRouterLinkDeleteImpact(path, fmt.Sprintf("tunnel %d for VRF %d on router %d", tunnelID, vrfID, routerID))
}

// GetRouterVRFIPSecPeerDeleteImpact returns what uses an IPsec peer.
func (c *V3Client) GetRouterVRFIPSecPeerDeleteImpact(routerID, vrfID, peerID int) (*RouterLinkDeleteImpact, error) {
	path := fmt.Sprintf("/cloud-routing/routers/%d/config/vrfs/%d/ipSec/peers/%d/delete-impact", routerID, vrfID, peerID)
	return c.getRouterLinkDeleteImpact(path, fmt.Sprintf("IPsec peer %d for VRF %d on router %d", peerID, vrfID, routerID))
}

// GetRouterVRFInterfaceDeleteImpact returns what uses an interface.
func (c *V3Client) GetRouterVRFInterfaceDeleteImpact(routerID, vrfID, interfaceID int) (*RouterLinkDeleteImpact, error) {
	path := fmt.Sprintf("/cloud-routing/routers/%d/config/vrfs/%d/interfaces/%d/delete-impact", routerID, vrfID, interfaceID)
	return c.getRouterLinkDeleteImpact(path, fmt.Sprintf("interface %d for VRF %d on router %d", interfaceID, vrfID, routerID))
}

// DeleteRouterVRFTunnelCascade deletes a tunnel and what uses it.
func (c *V3Client) DeleteRouterVRFTunnelCascade(routerID, vrfID, tunnelID int) error {
	path := fmt.Sprintf("/cloud-routing/routers/%d/config/vrfs/%d/tunnels/%d?cascade=true", routerID, vrfID, tunnelID)
	if _, err := c.del(path); err != nil {
		return fmt.Errorf("failed to delete tunnel %d with its dependents for VRF %d on router %d: %w", tunnelID, vrfID, routerID, err)
	}
	return nil
}

// DeleteRouterVRFIPSecPeerCascade deletes an IPsec peer and what uses it.
func (c *V3Client) DeleteRouterVRFIPSecPeerCascade(routerID, vrfID, peerID int) error {
	path := fmt.Sprintf("/cloud-routing/routers/%d/config/vrfs/%d/ipSec/peers/%d?cascade=true", routerID, vrfID, peerID)
	if _, err := c.del(path); err != nil {
		return fmt.Errorf("failed to delete IPsec peer %d with its dependents for VRF %d on router %d: %w", peerID, vrfID, routerID, err)
	}
	return nil
}

// DeleteRouterVRFInterfaceCascade deletes an interface and what uses it.
func (c *V3Client) DeleteRouterVRFInterfaceCascade(routerID, vrfID, interfaceID int) error {
	path := fmt.Sprintf("/cloud-routing/routers/%d/config/vrfs/%d/interfaces/%d?cascade=true", routerID, vrfID, interfaceID)
	if _, err := c.del(path); err != nil {
		return fmt.Errorf("failed to delete interface %d with its dependents for VRF %d on router %d: %w", interfaceID, vrfID, routerID, err)
	}
	return nil
}
