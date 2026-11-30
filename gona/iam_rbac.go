package gona

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"sort"
)

// IAM permission scopes.
const (
	IAMScopeOwn     = 10
	IAMScopeAccount = 20
)

// IAMRolePermission is one permission a role grants.
type IAMRolePermission struct {
	Scope     int  `json:"scope"`
	Use       bool `json:"use"`
	Delegate  bool `json:"delegate"`
	Inherited bool `json:"inherited"`
}

// IAMRoleParent names the system role a custom role derives from.
type IAMRoleParent struct {
	ID   int    `json:"id"`
	Slug string `json:"slug"`
	Name string `json:"name"`
}

// IAMRolePermissions is a role's effective permissions by key.
type IAMRolePermissions map[string]IAMRolePermission

// UnmarshalJSON accepts an empty list for a role without permissions.
func (p *IAMRolePermissions) UnmarshalJSON(data []byte) error {
	if string(bytes.TrimSpace(data)) == "[]" {
		*p = IAMRolePermissions{}
		return nil
	}
	m := map[string]IAMRolePermission{}
	if err := json.Unmarshal(data, &m); err != nil {
		return err
	}
	*p = m
	return nil
}

// IAMRoleDetail is a role with its effective permissions.
type IAMRoleDetail struct {
	ID                 int                `json:"id"`
	Slug               string             `json:"slug"`
	Name               string             `json:"name"`
	Description        string             `json:"description"`
	IsSystem           bool               `json:"is_system"`
	IsActive           bool               `json:"is_active"`
	Assignable         bool               `json:"assignable"`
	Members            int                `json:"members"`
	SessionIdleTimeout *int               `json:"session_idle_timeout"`
	SessionMaxDuration *int               `json:"session_max_duration"`
	Permissions        IAMRolePermissions `json:"permissions"`
	Parent             *IAMRoleParent     `json:"parent"`
}

// IAMRolePermissionOverride is one permission row of a custom role. Use and Delegate both false
// removes a permission the parent role grants.
type IAMRolePermissionOverride struct {
	Scope    *int `json:"scope"`
	Use      bool `json:"use"`
	Delegate bool `json:"delegate"`
}

// IAMRoleRequest creates or updates a custom role. On update, Permissions replaces the role's rows.
type IAMRoleRequest struct {
	Slug               string                               `json:"slug,omitempty"`
	Name               string                               `json:"name,omitempty"`
	Description        string                               `json:"description"`
	ParentRoleID       int                                  `json:"parent_role_id,omitempty"`
	SessionIdleTimeout *int                                 `json:"session_idle_timeout,omitempty"`
	SessionMaxDuration *int                                 `json:"session_max_duration,omitempty"`
	Permissions        map[string]IAMRolePermissionOverride `json:"permissions"`
}

// GetIAMRole returns a role with its effective permissions; one that does not exist is IsNotFound.
func (c *Client) GetIAMRole(id int) (*IAMRoleDetail, error) {
	var role IAMRoleDetail
	if err := c.get(context.Background(), fmt.Sprintf("iam/roles/%d", id), &role); err != nil {
		return nil, fmt.Errorf("get IAM role %d: %w", id, err)
	}
	return &role, nil
}

// CreateIAMRole creates a custom role.
func (c *Client) CreateIAMRole(req *IAMRoleRequest) (*IAMRoleDetail, error) {
	body, err := json.Marshal(req)
	if err != nil {
		return nil, err
	}
	var role IAMRoleDetail
	if err := c.postJSON(context.Background(), "iam/roles", body, &role); err != nil {
		return nil, fmt.Errorf("create IAM role: %w", err)
	}
	return &role, nil
}

// UpdateIAMRole updates a custom role.
func (c *Client) UpdateIAMRole(id int, req *IAMRoleRequest) (*IAMRoleDetail, error) {
	r := *req
	r.Slug = ""
	r.ParentRoleID = 0
	body, err := json.Marshal(r)
	if err != nil {
		return nil, err
	}
	var role IAMRoleDetail
	if err := c.putJSON(context.Background(), fmt.Sprintf("iam/roles/%d", id), body, &role); err != nil {
		return nil, fmt.Errorf("update IAM role %d: %w", id, err)
	}
	return &role, nil
}

// DeleteIAMRole deletes a custom role.
func (c *Client) DeleteIAMRole(id int) error {
	if err := c.delete(context.Background(), fmt.Sprintf("iam/roles/%d", id), nil, nil); err != nil {
		return fmt.Errorf("delete IAM role %d: %w", id, err)
	}
	return nil
}

// IAMRoleAssignment is a role held by a team member.
type IAMRoleAssignment struct {
	ID        int     `json:"id"`
	Slug      string  `json:"slug"`
	Name      string  `json:"name"`
	IsSystem  bool    `json:"is_system"`
	ExpiresAt *string `json:"expires_at"`
	Source    string  `json:"source"`
}

// IAMPermissionSource is one place an effective permission comes from: direct, or a role.
type IAMPermissionSource struct {
	Source    string  `json:"source"`
	Reference *string `json:"reference"`
	ExpiresAt *string `json:"expires_at"`
	Use       bool    `json:"use"`
	Delegate  bool    `json:"delegate"`
}

// IAMEffectivePermission is a permission a team member holds, merged over its sources.
type IAMEffectivePermission struct {
	Key      string                `json:"key"`
	Scope    int                   `json:"scope"`
	Use      bool                  `json:"use"`
	Delegate bool                  `json:"delegate"`
	Sources  []IAMPermissionSource `json:"sources"`
}

// IAMPrincipal is a team member with their roles and effective permissions.
type IAMPrincipal struct {
	SubID       int                      `json:"sub_id"`
	Email       string                   `json:"email"`
	FirstName   string                   `json:"first_name"`
	LastName    string                   `json:"last_name"`
	Roles       []IAMRoleAssignment      `json:"roles"`
	Permissions []IAMEffectivePermission `json:"permissions"`
}

// ListIAMPrincipals returns the account's team members.
func (c *Client) ListIAMPrincipals() ([]IAMPrincipal, error) {
	var principals []IAMPrincipal
	for page := 1; ; page++ {
		var rows []IAMPrincipal
		last, err := c.getPage(context.Background(), fmt.Sprintf("iam/principals?page=%d&per_page=100", page), &rows)
		if err != nil {
			return nil, fmt.Errorf("list IAM principals: %w", err)
		}
		principals = append(principals, rows...)
		if page >= last {
			return principals, nil
		}
	}
}

// GetIAMPrincipal returns a team member's roles and effective permissions.
func (c *Client) GetIAMPrincipal(subID int) (*IAMPrincipal, error) {
	var principal IAMPrincipal
	if err := c.get(context.Background(), fmt.Sprintf("iam/principals/%d", subID), &principal); err != nil {
		return nil, fmt.Errorf("get IAM principal %d: %w", subID, err)
	}
	return &principal, nil
}

// AssignIAMRole gives a team member a role, or changes when an assignment they hold expires.
func (c *Client) AssignIAMRole(subID, roleID int, expiresAt *string) error {
	body, err := json.Marshal(map[string]interface{}{"sub_id": subID, "role_id": roleID, "expires_at": expiresAt})
	if err != nil {
		return err
	}
	if err := c.postJSON(context.Background(), "iam/assignments", body, nil); err != nil {
		return fmt.Errorf("assign IAM role %d to %d: %w", roleID, subID, err)
	}
	return nil
}

// UnassignIAMRole takes a role from a team member.
func (c *Client) UnassignIAMRole(subID, roleID int) error {
	if err := c.delete(context.Background(), fmt.Sprintf("iam/assignments/%d/%d", subID, roleID), nil, nil); err != nil {
		return fmt.Errorf("unassign IAM role %d from %d: %w", roleID, subID, err)
	}
	return nil
}

// IAMPermissionGrant is a permission granted directly to a team member.
type IAMPermissionGrant struct {
	PermissionKey string  `json:"permission_key"`
	Scope         int     `json:"scope"`
	Use           bool    `json:"use"`
	Delegate      bool    `json:"delegate"`
	ExpiresAt     *string `json:"expires_at"`
}

// GrantIAMPermissions grants permissions directly to a team member, replacing any direct grant
// of the same keys.
func (c *Client) GrantIAMPermissions(subID int, grants []IAMPermissionGrant) error {
	body, err := json.Marshal(map[string]interface{}{"sub_id": subID, "permissions": grants})
	if err != nil {
		return err
	}
	if err := c.postJSON(context.Background(), "iam/grants", body, nil); err != nil {
		return fmt.Errorf("grant IAM permissions to %d: %w", subID, err)
	}
	return nil
}

// RevokeIAMPermissions removes direct grants from a team member.
func (c *Client) RevokeIAMPermissions(subID int, keys []string) error {
	body, err := json.Marshal(map[string][]string{"permission_keys": keys})
	if err != nil {
		return err
	}
	ctx := context.Background()
	req, err := c.newRequest(ctx, http.MethodDelete, fmt.Sprintf("iam/grants/%d", subID), bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	if err := c.do(req, nil); err != nil {
		return fmt.Errorf("revoke IAM permissions from %d: %w", subID, err)
	}
	return nil
}

// IAMPermissionDefinition is one permission in the catalog.
type IAMPermissionDefinition struct {
	Key         string   `json:"key"`
	Label       string   `json:"label"`
	Description string   `json:"description"`
	Risk        string   `json:"risk"`
	Scopes      []string `json:"scopes"`
	OwnerOnly   bool     `json:"owner_only"`
	Blessed     bool     `json:"blessed"`
	Group       string   `json:"-"`
}

// IAMPermissionCatalog lists every permission, and the baseline keys every principal holds.
type IAMPermissionCatalog struct {
	Permissions []IAMPermissionDefinition
	Baseline    []string
}

// GetIAMPermissionCatalog returns the permission catalog.
func (c *Client) GetIAMPermissionCatalog() (*IAMPermissionCatalog, error) {
	var raw struct {
		Groups   map[string][]IAMPermissionDefinition `json:"groups"`
		Baseline []string                             `json:"baseline"`
	}
	if err := c.get(context.Background(), "iam/permission-catalog", &raw); err != nil {
		return nil, fmt.Errorf("get IAM permission catalog: %w", err)
	}
	catalog := &IAMPermissionCatalog{Baseline: raw.Baseline}
	for group, defs := range raw.Groups {
		for _, def := range defs {
			def.Group = group
			catalog.Permissions = append(catalog.Permissions, def)
		}
	}
	sort.Slice(catalog.Permissions, func(i, j int) bool { return catalog.Permissions[i].Key < catalog.Permissions[j].Key })
	return catalog, nil
}
