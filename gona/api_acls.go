package gona

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"
)

// APIACL is one API key allowlist entry on the account.
type APIACL struct {
	ID          int              `json:"id"`
	Type        int              `json:"type"`
	StartIP     string           `json:"start_ip"`
	EndIP       string           `json:"end_ip"`
	Bits        int              `json:"bits"`
	SubID       int              `json:"sub_id"`
	CreatedAt   string           `json:"created_at"`
	Description string           `json:"description"`
	Editable    bool             `json:"editable"`
	Resources   []APIACLResource `json:"resources"`
}

// APIACLResource is a platform resource holding an APIACL entry.
type APIACLResource struct {
	ResourceType  string `json:"resource_type"`
	ResourceID    int    `json:"resource_id"`
	ResourceLabel string `json:"resource_label"`
}

// ListAPIACLs returns the account's API key allowlist entries, or one team member's with subUserID.
func (c *Client) ListAPIACLs(subUserID *int) ([]APIACL, error) {
	path := "account/api-acls"
	if subUserID != nil {
		values := url.Values{}
		values.Set("sub_user_id", strconv.Itoa(*subUserID))
		path += "?" + values.Encode()
	}

	var acls []APIACL
	if err := c.get(context.Background(), path, &acls); err != nil {
		return nil, fmt.Errorf("list API ACLs: %w", err)
	}
	return acls, nil
}

// GetAPIACL returns an API ACL entry; a missing entry is IsNotFound.
func (c *Client) GetAPIACL(id int) (*APIACL, error) {
	var acl APIACL
	if err := c.get(context.Background(), fmt.Sprintf("account/api-acls/%d", id), &acl); err != nil {
		return nil, fmt.Errorf("get API ACL %d: %w", id, err)
	}
	return &acl, nil
}

// APIACLRequest creates an API ACL entry. SubUserID nil uses the caller's default scope.
type APIACLRequest struct {
	CIDR        string `json:"cidr"`
	Description string `json:"description"`
	SubUserID   *int   `json:"sub_user_id,omitempty"`
}

// CreateAPIACL adds an API key allowlist entry.
func (c *Client) CreateAPIACL(req APIACLRequest) (*APIACL, error) {
	body, err := json.Marshal(req)
	if err != nil {
		return nil, err
	}
	var acl APIACL
	if err := c.postJSON(context.Background(), "account/api-acls", body, &acl); err != nil {
		return nil, fmt.Errorf("create API ACL: %w", err)
	}
	return &acl, nil
}

// UpdateAPIACL changes an entry's range and description; its scope stays the same.
func (c *Client) UpdateAPIACL(id int, cidr, description string) (*APIACL, error) {
	body, err := json.Marshal(map[string]interface{}{"id": id, "cidr": cidr, "description": description})
	if err != nil {
		return nil, err
	}
	var acl APIACL
	if err := c.patch(context.Background(), "account/api-acls", body, &acl); err != nil {
		return nil, fmt.Errorf("update API ACL %d: %w", id, err)
	}
	return &acl, nil
}

// DeleteAPIACL removes an entry.
func (c *Client) DeleteAPIACL(id int) error {
	if err := c.delete(context.Background(), fmt.Sprintf("account/api-acls/%d", id), nil, nil); err != nil {
		return fmt.Errorf("delete API ACL %d: %w", id, err)
	}
	return nil
}
