package gona

import (
	"encoding/json"
	"fmt"
)

const (
	VPCGatewayRouteKindStatic     = "static"
	VPCGatewayRouteKindAttachment = "attachment"
	VPCGatewayRouteKindSystem     = "system"
	VPCGatewayRouteStatePending   = "pending"
	VPCGatewayRouteStateApplied   = "applied"
	VPCGatewayRouteStateFailed    = "failed"
	VPCGatewayRouteStateDeleting  = "deleting"
)

type VPCGatewayRoute struct {
	RowID         string          `json:"rowId"`
	RouteID       int             `json:"routeId"`
	Kind          string          `json:"kind"`
	AttachmentID  int             `json:"attachmentId"`
	Destination   string          `json:"destination"`
	NextHops      []string        `json:"nextHops"`
	Description   string          `json:"description"`
	Source        json.RawMessage `json:"source"`
	SystemSource  json.RawMessage `json:"systemSource"`
	State         string          `json:"state"`
	FailureReason string          `json:"failureReason"`
	Timestamps    struct {
		CreatedOn      string `json:"createdOn"`
		FirstAppliedOn string `json:"firstAppliedOn"`
	} `json:"timestamps"`
}

type CreateVPCGatewayRouteRequest struct {
	Network     string `json:"network"`
	NextHop     string `json:"nextHop"`
	Description string `json:"description,omitempty"`
}

type UpdateVPCGatewayRouteRequest struct {
	NextHop     string  `json:"nextHop"`
	Description *string `json:"description"`
}

func (c *V3Client) ListVPCGatewayRoutes(vpcID int) ([]VPCGatewayRoute, error) {
	resp, err := c.getList(fmt.Sprintf("/vpcs/%d/gateway/routes", vpcID))
	if err != nil {
		return nil, fmt.Errorf("list gateway routes for VPC %d: %w", vpcID, err)
	}
	var routes []VPCGatewayRoute
	if err := json.Unmarshal(resp.Data, &routes); err != nil {
		return nil, fmt.Errorf("decode gateway routes: %w", err)
	}
	return routes, nil
}

func (c *V3Client) GetVPCGatewayRoute(vpcID, routeID int) (*VPCGatewayRoute, error) {
	routes, err := c.ListVPCGatewayRoutes(vpcID)
	if err != nil {
		return nil, fmt.Errorf("get gateway route %d: %w", routeID, err)
	}
	for _, route := range routes {
		if routeID > 0 && route.RouteID == routeID {
			return &route, nil
		}
	}
	return nil, &V3NotFoundError{StatusCode: 404, Body: fmt.Sprintf("gateway route %d not found in VPC %d", routeID, vpcID)}
}

func (c *V3Client) CreateVPCGatewayRoute(vpcID int, req *CreateVPCGatewayRouteRequest) (int, error) {
	if req == nil {
		return 0, fmt.Errorf("create gateway route: request is nil")
	}
	body := struct {
		IPVersion int `json:"ipVersion"`
		CreateVPCGatewayRouteRequest
	}{IPVersion: 4, CreateVPCGatewayRouteRequest: *req}
	resp, err := c.post(fmt.Sprintf("/vpcs/%d/gateway/routes", vpcID), &body)
	if err != nil {
		return 0, fmt.Errorf("create gateway route for VPC %d: %w", vpcID, err)
	}
	var out struct {
		RouteID int `json:"routeId"`
	}
	if err := json.Unmarshal(resp.Data, &out); err != nil {
		return 0, fmt.Errorf("decode created gateway route: %w", err)
	}
	if out.RouteID < 1 {
		return 0, fmt.Errorf("create gateway route: invalid route ID %d", out.RouteID)
	}
	return out.RouteID, nil
}

// UpdateVPCGatewayRoute sends a PATCH, which also makes the platform retry a failed route.
// The destination cannot change. A nil description clears it.
func (c *V3Client) UpdateVPCGatewayRoute(vpcID, routeID int, req *UpdateVPCGatewayRouteRequest) error {
	if req == nil {
		return fmt.Errorf("update gateway route: request is nil")
	}
	_, err := c.patch(fmt.Sprintf("/vpcs/%d/gateway/routes/%d", vpcID, routeID), req)
	if err != nil {
		return fmt.Errorf("update gateway route %d for VPC %d: %w", routeID, vpcID, err)
	}
	return nil
}

// DeleteVPCGatewayRoute is asynchronous: the route lists as deleting until it is withdrawn.
func (c *V3Client) DeleteVPCGatewayRoute(vpcID, routeID int) error {
	_, err := c.del(fmt.Sprintf("/vpcs/%d/gateway/routes/%d", vpcID, routeID))
	if err != nil {
		return fmt.Errorf("delete gateway route %d for VPC %d: %w", routeID, vpcID, err)
	}
	return nil
}
