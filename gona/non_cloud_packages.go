package gona

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"sort"
)

type NonCloudPackageDetails struct {
	DCName       string `json:"dc_name"`
	IATACode     string `json:"iata_code"`
	BWCommit     string `json:"bw_commit"`
	OverageType  string `json:"overage_type"`
	OverageRate  string `json:"overage_rate"`
	AggBWMbPkgID string `json:"agg_bw_mbpkgid"`
}

type ColocationPackage struct {
	MBPkgID       int                    `json:"mbpkgid"`
	PackageStatus string                 `json:"package_status"`
	FQDN          string                 `json:"fqdn"`
	BillingCycle  string                 `json:"billingcycle"`
	NextDueDate   string                 `json:"nextduedate"`
	Amount        string                 `json:"amount"`
	Details       NonCloudPackageDetails `json:"details"`
	Status        string                 `json:"status"`
}

type TransitPackage struct {
	MBPkgID       int                    `json:"mbpkgid"`
	PackageStatus string                 `json:"package_status"`
	FQDN          string                 `json:"fqdn"`
	BillingCycle  string                 `json:"billingcycle"`
	NextDueDate   string                 `json:"nextduedate"`
	Amount        string                 `json:"amount"`
	Details       NonCloudPackageDetails `json:"details"`
	Status        string                 `json:"status"`
}

func (c *Client) GetColocationPackages() ([]ColocationPackage, error) {
	var raw json.RawMessage
	if err := c.get(context.Background(), "colo/packages", &raw); err != nil {
		return nil, err
	}
	var byID map[string]ColocationPackage
	if err := decodePackagesByID(raw, &byID); err != nil {
		return nil, err
	}

	packages := make([]ColocationPackage, 0, len(byID))
	for _, pkg := range byID {
		packages = append(packages, pkg)
	}
	sort.Slice(packages, func(i, j int) bool {
		return packages[i].MBPkgID < packages[j].MBPkgID
	})

	return packages, nil
}

// GetColocationPackage returns a colocation package by mbpkgid.
func (c *Client) GetColocationPackage(mbPkgID int) (ColocationPackage, error) {
	var pkg ColocationPackage
	path := fmt.Sprintf("colo/package/%d", mbPkgID)
	if err := c.get(context.Background(), path, &pkg); err != nil {
		return ColocationPackage{}, fmt.Errorf("get colocation package %d: %w", mbPkgID, err)
	}
	if pkg.MBPkgID == 0 {
		return ColocationPackage{}, &NotFoundError{
			Method:     "GET",
			URL:        fmt.Sprintf("colo/package/%d", mbPkgID),
			StatusCode: 200,
			Code:       200,
			Message:    fmt.Sprintf("colocation package %d returned no package, so it does not exist", mbPkgID),
		}
	}
	return pkg, nil
}

func (c *Client) GetTransitPackages() ([]TransitPackage, error) {
	var raw json.RawMessage
	if err := c.get(context.Background(), "transit/packages", &raw); err != nil {
		return nil, err
	}
	var byID map[string]TransitPackage
	if err := decodePackagesByID(raw, &byID); err != nil {
		return nil, err
	}

	packages := make([]TransitPackage, 0, len(byID))
	for _, pkg := range byID {
		packages = append(packages, pkg)
	}
	sort.Slice(packages, func(i, j int) bool {
		return packages[i].MBPkgID < packages[j].MBPkgID
	})

	return packages, nil
}

// GetTransitPackage returns a transit package by mbpkgid.
func (c *Client) GetTransitPackage(mbPkgID int) (TransitPackage, error) {
	var pkg TransitPackage
	path := fmt.Sprintf("transit/package/%d", mbPkgID)
	if err := c.get(context.Background(), path, &pkg); err != nil {
		return TransitPackage{}, fmt.Errorf("get transit package %d: %w", mbPkgID, err)
	}
	if pkg.MBPkgID == 0 {
		return TransitPackage{}, &NotFoundError{
			Method:     "GET",
			URL:        fmt.Sprintf("transit/package/%d", mbPkgID),
			StatusCode: 200,
			Code:       200,
			Message:    fmt.Sprintf("transit package %d returned no package, so it does not exist", mbPkgID),
		}
	}
	return pkg, nil
}

// decodePackagesByID decodes a package list keyed by mbpkgid, treating [] as empty.
func decodePackagesByID(raw json.RawMessage, v interface{}) error {
	if t := bytes.TrimSpace(raw); len(t) == 0 || bytes.Equal(t, []byte("[]")) || bytes.Equal(t, []byte("null")) {
		return nil
	}
	return json.Unmarshal(raw, v)
}
