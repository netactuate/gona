package gona

import (
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"
)

// RouterConfigVersion is one stored snapshot of a cloud router's configuration.
// Config is set only by GetRouterConfigVersion, with secrets masked as "********".
type RouterConfigVersion struct {
	Version   int             `json:"version"`
	CreatedOn string          `json:"createdOn"`
	Summary   string          `json:"summary"`
	Config    json.RawMessage `json:"config,omitempty"`
}

// RouterConfigChange is one change between two stored versions, or one step of
// a restore preview. Op is "set" or "delete".
type RouterConfigChange struct {
	Op    string          `json:"op"`
	Path  []string        `json:"path"`
	Value json.RawMessage `json:"value,omitempty"`
}

// RouterConfigRestorePreview is what restoring a version would change. Count and
// Digest are passed back in RestoreRouterConfigVersionRequest.
type RouterConfigRestorePreview struct {
	Version     int                  `json:"version"`
	Changes     []RouterConfigChange `json:"changes"`
	NeedsSecret [][]string           `json:"needsSecret"`
	Count       int                  `json:"count"`
	Digest      string               `json:"digest"`
}

// RestoreRouterConfigVersionRequest confirms a restore with the preview's Count
// and Digest.
type RestoreRouterConfigVersionRequest struct {
	Confirm        bool   `json:"confirm"`
	ExpectedCount  int    `json:"expectedCount"`
	ExpectedDigest string `json:"expectedDigest"`
}

// RestoreRouterConfigVersionResponse carries the new version the restore was
// recorded as.
type RestoreRouterConfigVersionResponse struct {
	Version int `json:"version"`
}

// ListRouterConfigVersions returns stored versions newest first, without their
// configuration. limit (1-200, API default 50) and before (only versions below
// it) are sent only when greater than zero.
func (c *V3Client) ListRouterConfigVersions(routerID, limit, before int) ([]RouterConfigVersion, error) {
	path := fmt.Sprintf("/cloud-routing/routers/%d/config-versions", routerID)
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
		return nil, fmt.Errorf("failed to list config versions for router %d: %w", routerID, err)
	}

	var versions []RouterConfigVersion
	if err := json.Unmarshal(resp.Data, &versions); err != nil {
		return nil, fmt.Errorf("failed to unmarshal router config versions: %w", err)
	}

	return versions, nil
}

// GetRouterConfigVersion returns one stored version with its masked
// configuration. A version that isn't stored is an IsV3NotFound error.
func (c *V3Client) GetRouterConfigVersion(routerID, version int) (*RouterConfigVersion, error) {
	path := fmt.Sprintf("/cloud-routing/routers/%d/config-versions/%d", routerID, version)

	resp, err := c.get(path)
	if err != nil {
		return nil, fmt.Errorf("failed to get config version %d for router %d: %w", version, routerID, err)
	}

	var v RouterConfigVersion
	if err := json.Unmarshal(resp.Data, &v); err != nil {
		return nil, fmt.Errorf("failed to unmarshal router config version: %w", err)
	}

	return &v, nil
}

// GetRouterConfigVersionDiff returns the changes from version against to
// version. With against 0 (not sent) the API compares with the previous stored
// version. A missing version or comparison version is an IsV3NotFound error.
func (c *V3Client) GetRouterConfigVersionDiff(routerID, version, against int) ([]RouterConfigChange, error) {
	path := fmt.Sprintf("/cloud-routing/routers/%d/config-versions/%d/diff", routerID, version)
	if against > 0 {
		path += "?" + url.Values{"against": {strconv.Itoa(against)}}.Encode()
	}

	resp, err := c.get(path)
	if err != nil {
		return nil, fmt.Errorf("failed to get config version %d diff for router %d: %w", version, routerID, err)
	}

	var changes []RouterConfigChange
	if err := json.Unmarshal(resp.Data, &changes); err != nil {
		return nil, fmt.Errorf("failed to unmarshal router config version diff: %w", err)
	}

	return changes, nil
}

// PreviewRouterConfigRestore reads the live router and reports what restoring
// version would change. It writes nothing.
func (c *V3Client) PreviewRouterConfigRestore(routerID, version int) (*RouterConfigRestorePreview, error) {
	path := fmt.Sprintf("/cloud-routing/routers/%d/config-versions/%d/restore", routerID, version)

	resp, err := c.get(path)
	if err != nil {
		return nil, fmt.Errorf("failed to preview config version %d restore for router %d: %w", version, routerID, err)
	}

	var preview RouterConfigRestorePreview
	if err := json.Unmarshal(resp.Data, &preview); err != nil {
		return nil, fmt.Errorf("failed to unmarshal router config restore preview: %w", err)
	}

	return &preview, nil
}

// RestoreRouterConfigVersion restores the router's configuration to a stored
// version and returns the new version it is recorded as.
func (c *V3Client) RestoreRouterConfigVersion(routerID, version int, req RestoreRouterConfigVersionRequest) (*RestoreRouterConfigVersionResponse, error) {
	path := fmt.Sprintf("/cloud-routing/routers/%d/config-versions/%d/restore", routerID, version)

	resp, err := c.post(path, req)
	if err != nil {
		return nil, fmt.Errorf("failed to restore config version %d for router %d: %w", version, routerID, err)
	}

	var restoreResp RestoreRouterConfigVersionResponse
	if err := json.Unmarshal(resp.Data, &restoreResp); err != nil {
		return nil, fmt.Errorf("failed to unmarshal router config restore response: %w", err)
	}

	return &restoreResp, nil
}
