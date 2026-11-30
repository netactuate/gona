package gona

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
)

// FederatedIdentity is a trust that lets tokens from an external identity provider be exchanged
// for API tokens with the grants below.
type FederatedIdentity struct {
	ID            int                           `json:"id"`
	PublicID      string                        `json:"public_id"`
	Name          string                        `json:"name"`
	Description   string                        `json:"description"`
	Status        string                        `json:"status"`
	Enabled       bool                          `json:"enabled"`
	Issuer        string                        `json:"issuer"`
	TokenType     string                        `json:"token_type"`
	Audience      string                        `json:"audience"`
	Subject       string                        `json:"subject"`
	TokenTTL      int                           `json:"token_ttl"`
	InheritAPIACL bool                          `json:"inherit_api_acl"`
	AllowAnyIP    bool                          `json:"allow_any_ip"`
	ResourceMode  string                        `json:"resource_mode"`
	RoleIDs       []int                         `json:"role_ids"`
	Permissions   []FederatedIdentityPermission `json:"permissions"`
	ACLs          []FederatedIdentityACL        `json:"acls"`
	Resources     []FederatedIdentityResource   `json:"resources"`
	LastUsedAt    string                        `json:"last_used_at"`
	LastUsedIP    string                        `json:"last_used_ip"`
	LastExchange  *FederatedIdentityExchange    `json:"last_exchange"`
}

// FederatedIdentityPermission is one permission granted to a federated identity's tokens.
type FederatedIdentityPermission struct {
	PermissionKey string `json:"permission_key"`
	Scope         int    `json:"scope"`
}

// FederatedIdentityACL is one address range a federated identity's tokens may be used from.
type FederatedIdentityACL struct {
	CIDR        string `json:"cidr"`
	Description string `json:"description,omitempty"`
}

// FederatedIdentityResource is one resource a federated identity's tokens are limited to.
type FederatedIdentityResource struct {
	Type       string `json:"type"`
	ResourceID int    `json:"resource_id"`
}

// FederatedIdentityExchange is the outcome of the latest token exchange for an identity.
type FederatedIdentityExchange struct {
	Result        string `json:"result"`
	Reason        string `json:"reason"`
	ReasonMessage string `json:"reason_message"`
	IP            string `json:"ip"`
	Created       string `json:"created"`
}

// FederatedIdentityRequest creates or updates a federated identity. TokenType and Subject are
// read on create only; Enabled on update only. Every grant list is sent, and replaces the
// identity's list on update.
type FederatedIdentityRequest struct {
	Name          string                            `json:"name"`
	Description   string                            `json:"description"`
	TokenType     string                            `json:"token_type,omitempty"`
	Subject       string                            `json:"subject,omitempty"`
	TokenTTL      int                               `json:"token_ttl,omitempty"`
	InheritAPIACL bool                              `json:"inherit_api_acl"`
	AllowAnyIP    bool                              `json:"allow_any_ip"`
	ResourceMode  string                            `json:"resource_mode,omitempty"`
	Enabled       *bool                             `json:"enabled,omitempty"`
	RoleIDs       []int                             `json:"role_ids"`
	Permissions   FederatedIdentityPermissionGrants `json:"permissions"`
	ACLs          []FederatedIdentityACL            `json:"acls"`
	Resources     []FederatedIdentityResourceGrant  `json:"resources"`
}

// FederatedIdentityPermissionGrants maps a permission key to its scope.
type FederatedIdentityPermissionGrants map[string]int

// MarshalJSON writes {"key":{"scope":N}}, or [] when there are none.
func (g FederatedIdentityPermissionGrants) MarshalJSON() ([]byte, error) {
	if len(g) == 0 {
		return []byte("[]"), nil
	}
	out := make(map[string]map[string]int, len(g))
	for key, scope := range g {
		out[key] = map[string]int{"scope": scope}
	}
	return json.Marshal(out)
}

// FederatedIdentityResourceGrant names a resource in a create or update request.
type FederatedIdentityResourceGrant struct {
	Type string `json:"type"`
	ID   int    `json:"id"`
}

// IAMRole is a role that can be granted to API tokens and federated identities.
type IAMRole struct {
	ID          int    `json:"id"`
	Slug        string `json:"slug"`
	Name        string `json:"name"`
	Description string `json:"description"`
	IsSystem    bool   `json:"is_system"`
	IsActive    bool   `json:"is_active"`
	Assignable  bool   `json:"assignable"`
}

func (r *FederatedIdentityRequest) normalize() {
	if r.RoleIDs == nil {
		r.RoleIDs = []int{}
	}
	if r.ACLs == nil {
		r.ACLs = []FederatedIdentityACL{}
	}
	if r.Resources == nil {
		r.Resources = []FederatedIdentityResourceGrant{}
	}
}

// CreateFederatedIdentity creates a federated identity.
func (c *Client) CreateFederatedIdentity(req *FederatedIdentityRequest) (*FederatedIdentity, error) {
	req.normalize()
	body, err := json.Marshal(req)
	if err != nil {
		return nil, err
	}
	var identity FederatedIdentity
	if err := c.postJSON(context.Background(), "iam/federated-identities", body, &identity); err != nil {
		return nil, fmt.Errorf("create federated identity: %w", err)
	}
	return &identity, nil
}

// GetFederatedIdentity returns a federated identity; one that does not exist is IsNotFound.
func (c *Client) GetFederatedIdentity(id int) (*FederatedIdentity, error) {
	var identity FederatedIdentity
	if err := c.get(context.Background(), fmt.Sprintf("iam/federated-identities/%d", id), &identity); err != nil {
		return nil, fmt.Errorf("get federated identity %d: %w", id, err)
	}
	return &identity, nil
}

// UpdateFederatedIdentity updates a federated identity.
func (c *Client) UpdateFederatedIdentity(id int, req *FederatedIdentityRequest) (*FederatedIdentity, error) {
	req.normalize()
	req.TokenType = ""
	req.Subject = ""
	body, err := json.Marshal(req)
	if err != nil {
		return nil, err
	}
	var identity FederatedIdentity
	if err := c.putJSON(context.Background(), fmt.Sprintf("iam/federated-identities/%d", id), body, &identity); err != nil {
		return nil, fmt.Errorf("update federated identity %d: %w", id, err)
	}
	return &identity, nil
}

// DeleteFederatedIdentity deletes a federated identity.
func (c *Client) DeleteFederatedIdentity(id int) error {
	if err := c.delete(context.Background(), fmt.Sprintf("iam/federated-identities/%d", id), nil, nil); err != nil {
		return fmt.Errorf("delete federated identity %d: %w", id, err)
	}
	return nil
}

// ListIAMRoles returns every role visible to the account.
func (c *Client) ListIAMRoles() ([]IAMRole, error) {
	var roles []IAMRole
	for page := 1; ; page++ {
		var rows []IAMRole
		last, err := c.getPage(context.Background(), fmt.Sprintf("iam/roles?page=%d&per_page=100", page), &rows)
		if err != nil {
			return nil, fmt.Errorf("list IAM roles: %w", err)
		}
		roles = append(roles, rows...)
		if page >= last {
			return roles, nil
		}
	}
}

// getPage gets one page of a list answered as {"data":[...],"meta":{"pages":{"last":N}}} and
// returns the last page number.
func (c *Client) getPage(ctx context.Context, path string, data interface{}) (int, error) {
	req, err := c.newRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return 0, err
	}
	req, resp, body, err := c.send(req)
	if err != nil {
		return 0, err
	}
	var r struct {
		Message string          `json:"message"`
		Data    json.RawMessage `json:"data"`
		Meta    struct {
			Pages struct {
				Last int `json:"last"`
			} `json:"pages"`
		} `json:"meta"`
	}
	if err := json.Unmarshal(body, &r); err != nil {
		return 0, fmt.Errorf("could not unmarshal response (HTTP %d, %d bytes)", resp.StatusCode, len(body))
	}
	if !isHTTPSuccess(resp.StatusCode) {
		return 0, fmt.Errorf("got an error response on GET %s: HTTP %d: %s", redactURL(req.URL), resp.StatusCode, r.Message)
	}
	if err := json.Unmarshal(r.Data, data); err != nil {
		return 0, fmt.Errorf("could not unmarshal response data (%d bytes): %w", len(r.Data), err)
	}
	if r.Meta.Pages.Last < 1 {
		return 1, nil
	}
	return r.Meta.Pages.Last, nil
}
