package gona

import (
	"encoding/json"
	"fmt"
)

// RouterVRFAttachment is one row of a VRF's attachment list. The list includes
// detached and failed attachments.
type RouterVRFAttachment struct {
	AttachmentID  int     `json:"attachmentId"`
	RouterID      int     `json:"cloudRouter_id"`
	VrfID         int     `json:"vrfId"`
	Kind          string  `json:"kind"`
	Name          string  `json:"name"`
	IPv4CIDR      string  `json:"ipv4Cidr"`
	MAC           *string `json:"mac"`
	AttachMode    *string `json:"attachMode"`
	InterfaceID   *int    `json:"interfaceId"`
	State         string  `json:"state"`
	FailureReason *string `json:"failureReason"`
	// Timestamps are ISO 8601 UTC, nil until the event happens.
	RequestedOn       *string `json:"requestedOn"`
	AttachedOn        *string `json:"attachedOn"`
	FailedOn          *string `json:"failedOn"`
	DetachRequestedOn *string `json:"detachRequestedOn"`
	DetachedOn        *string `json:"detachedOn"`
	DeletedOn         *string `json:"deletedOn"`
	StateUpdatedOn    *string `json:"stateUpdatedOn"`
}

type CreateRouterVRFAttachmentRequest struct {
	Kind           string `json:"kind"`
	CustomerVLANID int    `json:"customerVlanId"`
	Name           string `json:"name"`
	IPv4CIDR       string `json:"ipv4Cidr"`
}

type CreateRouterVRFAttachmentResponse struct {
	AttachmentID int `json:"attachmentId"`
}

func (c *V3Client) ListRouterVRFAttachments(routerID, vrfID int) ([]RouterVRFAttachment, error) {
	path := fmt.Sprintf("/cloud-routing/routers/%d/config/vrfs/%d/attachments", routerID, vrfID)

	resp, err := c.get(path)
	if err != nil {
		return nil, fmt.Errorf("failed to list attachments for router %d VRF %d: %w", routerID, vrfID, err)
	}

	var attachments []RouterVRFAttachment
	if err := json.Unmarshal(resp.Data, &attachments); err != nil {
		return nil, fmt.Errorf("failed to unmarshal attachments: %w", err)
	}

	return attachments, nil
}

// GetRouterVRFAttachment finds an attachment in the list. A missing id is
// reported as a V3NotFoundError.
func (c *V3Client) GetRouterVRFAttachment(routerID, vrfID, attachmentID int) (*RouterVRFAttachment, error) {
	attachments, err := c.ListRouterVRFAttachments(routerID, vrfID)
	if err != nil {
		return nil, err
	}

	for _, attachment := range attachments {
		if attachment.AttachmentID == attachmentID {
			return &attachment, nil
		}
	}

	return nil, &V3NotFoundError{StatusCode: 404, Body: fmt.Sprintf("attachment %d not found in router %d VRF %d", attachmentID, routerID, vrfID)}
}

func (c *V3Client) CreateRouterVRFAttachment(routerID, vrfID int, req CreateRouterVRFAttachmentRequest) (*CreateRouterVRFAttachmentResponse, error) {
	path := fmt.Sprintf("/cloud-routing/routers/%d/config/vrfs/%d/attachments", routerID, vrfID)

	resp, err := c.post(path, req)
	if err != nil {
		return nil, fmt.Errorf("failed to create attachment for router %d VRF %d: %w", routerID, vrfID, err)
	}

	var createResp CreateRouterVRFAttachmentResponse
	if err := json.Unmarshal(resp.Data, &createResp); err != nil {
		return nil, fmt.Errorf("failed to unmarshal create attachment response: %w", err)
	}

	return &createResp, nil
}

// BindRouterVRFAttachment creates the attachment's interface in its VRF.
func (c *V3Client) BindRouterVRFAttachment(routerID, vrfID, attachmentID int) error {
	path := fmt.Sprintf("/cloud-routing/routers/%d/config/vrfs/%d/attachments/%d/bind", routerID, vrfID, attachmentID)

	if _, err := c.post(path, nil); err != nil {
		return fmt.Errorf("failed to bind attachment %d for router %d VRF %d: %w", attachmentID, routerID, vrfID, err)
	}

	return nil
}

// DeleteRouterVRFAttachment requests the detach. It does not remove the
// interface a bind created.
func (c *V3Client) DeleteRouterVRFAttachment(routerID, vrfID, attachmentID int) error {
	path := fmt.Sprintf("/cloud-routing/routers/%d/config/vrfs/%d/attachments/%d", routerID, vrfID, attachmentID)

	if _, err := c.del(path); err != nil {
		return fmt.Errorf("failed to delete attachment %d for router %d VRF %d: %w", attachmentID, routerID, vrfID, err)
	}

	return nil
}
