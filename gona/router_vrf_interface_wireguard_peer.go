package gona

import (
	"encoding/json"
	"fmt"
	"net"
	"strconv"
)

// WireguardPeerRemote is the endpoint a router dials to reach a peer.
type WireguardPeerRemote struct {
	Address string `json:"address"`
	Port    int    `json:"port"`
}

// UnmarshalJSON accepts the port as a number or as a string.
func (r *WireguardPeerRemote) UnmarshalJSON(data []byte) error {
	var raw struct {
		Address string          `json:"address"`
		Port    json.RawMessage `json:"port"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	r.Address = raw.Address
	r.Port = 0
	if len(raw.Port) == 0 || string(raw.Port) == "null" {
		return nil
	}
	var n int
	if err := json.Unmarshal(raw.Port, &n); err == nil {
		r.Port = n
		return nil
	}
	var s string
	if err := json.Unmarshal(raw.Port, &s); err != nil {
		return fmt.Errorf("remote port must be either number or string")
	}
	n, err := strconv.Atoi(s)
	if err != nil {
		return fmt.Errorf("remote port %q is not a number: %w", s, err)
	}
	r.Port = n
	return nil
}

// String renders the remote as host:port, with IPv6 addresses in brackets. A nil remote is "".
func (r *WireguardPeerRemote) String() string {
	if r == nil {
		return ""
	}
	return net.JoinHostPort(r.Address, strconv.Itoa(r.Port))
}

// ParseWireguardPeerRemote parses "address:port" (IPv6 as "[address]:port") into a remote.
// The address must be an IP address and the port 1-65535.
func ParseWireguardPeerRemote(s string) (*WireguardPeerRemote, error) {
	host, portStr, err := net.SplitHostPort(s)
	if err != nil {
		return nil, fmt.Errorf("remote %q must be address:port: %w", s, err)
	}
	if net.ParseIP(host) == nil {
		return nil, fmt.Errorf("remote %q: %q is not an IP address", s, host)
	}
	port, err := strconv.Atoi(portStr)
	if err != nil || port < 1 || port > 65535 {
		return nil, fmt.Errorf("remote %q: port must be 1-65535", s)
	}
	return &WireguardPeerRemote{Address: host, Port: port}, nil
}

type WireguardPeerAllowedIP struct {
	Network string `json:"network"`
}

type CreateRouterVRFInterfaceWireguardPeerRequest struct {
	AllowedIPs   []WireguardPeerAllowedIP `json:"allowedIps"`
	PublicKey    *string                  `json:"publicKey"`
	PreSharedKey *string                  `json:"preSharedKey"`
	Name         *string                  `json:"name"`
	Description  *string                  `json:"description"`
	Remote       *WireguardPeerRemote     `json:"remote"`
}

type CreateRouterVRFInterfaceWireguardPeerResponse struct {
	WireguardPeerID int `json:"wireguardPeerId"`
}

type RouterVRFInterfaceWireguardPeer struct {
	WireguardPeerID int                      `json:"wireguardPeerId"`
	AllowedIPs      []WireguardPeerAllowedIP `json:"allowedIps"`
	PublicKey       string                   `json:"publicKey"`
	PrivateKey      string                   `json:"privateKey"`
	PreSharedKey    *string                  `json:"preSharedKey"`
	Remote          *WireguardPeerRemote     `json:"remote"`
	Name            *string                  `json:"name"`
	Description     *string                  `json:"description"`
	// PersistentKeepalive is in seconds; 0 turns it off.
	PersistentKeepalive *int `json:"persistentKeepalive"`
}

// UpdateRouterVRFInterfaceWireguardPeerRequest replaces allowedIps and remote (nil removes the
// remote), name ("" clears it; nil keeps it) and description (nil clears it). A nil
// PreSharedKey or PersistentKeepalive keeps the current value; an empty PreSharedKey removes it.
type UpdateRouterVRFInterfaceWireguardPeerRequest struct {
	AllowedIPs          []WireguardPeerAllowedIP `json:"allowedIps"`
	Remote              *WireguardPeerRemote     `json:"remote"`
	Name                *string                  `json:"name"`
	Description         *string                  `json:"description"`
	PreSharedKey        *string                  `json:"preSharedKey,omitempty"`
	PersistentKeepalive *int                     `json:"persistentKeepalive,omitempty"`
}

type UpdateRouterVRFInterfaceWireguardPeerResponse = CreateRouterVRFInterfaceWireguardPeerResponse

func (c *V3Client) CreateRouterVRFInterfaceWireguardPeer(routerID int, vrfID int, interfaceID int, req CreateRouterVRFInterfaceWireguardPeerRequest) (*CreateRouterVRFInterfaceWireguardPeerResponse, error) {
	path := fmt.Sprintf("/cloud-routing/routers/%d/config/vrfs/%d/interfaces/%d/wireguard-peers", routerID, vrfID, interfaceID)

	resp, err := c.post(path, req)
	if err != nil {
		return nil, fmt.Errorf("failed to create wireguard peer on interface %d in VRF %d on router %d: %w", interfaceID, vrfID, routerID, err)
	}

	var createResp CreateRouterVRFInterfaceWireguardPeerResponse
	if err := json.Unmarshal(resp.Data, &createResp); err != nil {
		return nil, fmt.Errorf("failed to unmarshal create wireguard peer response: %w", err)
	}

	return &createResp, nil
}

func (c *V3Client) GetRouterVRFInterfaceWireguardPeer(routerID int, vrfID int, interfaceID int, wireguardPeerID int) (*RouterVRFInterfaceWireguardPeer, error) {
	path := fmt.Sprintf("/cloud-routing/routers/%d/config/vrfs/%d/interfaces/%d/wireguard-peers/%d", routerID, vrfID, interfaceID, wireguardPeerID)

	resp, err := c.get(path)
	if err != nil {
		return nil, fmt.Errorf("failed to get wireguard peer %d on interface %d in VRF %d on router %d: %w", wireguardPeerID, interfaceID, vrfID, routerID, err)
	}

	var peer RouterVRFInterfaceWireguardPeer
	if err := json.Unmarshal(resp.Data, &peer); err != nil {
		return nil, fmt.Errorf("failed to unmarshal wireguard peer response: %w", err)
	}

	return &peer, nil
}

func (c *V3Client) ListRouterVRFInterfaceWireguardPeers(routerID int, vrfID int, interfaceID int) ([]RouterVRFInterfaceWireguardPeer, error) {
	path := fmt.Sprintf("/cloud-routing/routers/%d/config/vrfs/%d/interfaces/%d/wireguard-peers", routerID, vrfID, interfaceID)

	resp, err := c.get(path)
	if err != nil {
		return nil, fmt.Errorf("failed to list wireguard peers on interface %d in VRF %d on router %d: %w", interfaceID, vrfID, routerID, err)
	}

	var peers []RouterVRFInterfaceWireguardPeer
	if err := json.Unmarshal(resp.Data, &peers); err != nil {
		return nil, fmt.Errorf("failed to unmarshal wireguard peers response: %w", err)
	}

	return peers, nil
}

func (c *V3Client) UpdateRouterVRFInterfaceWireguardPeer(routerID int, vrfID int, interfaceID int, wireguardPeerID int, req UpdateRouterVRFInterfaceWireguardPeerRequest) (*UpdateRouterVRFInterfaceWireguardPeerResponse, error) {
	path := fmt.Sprintf("/cloud-routing/routers/%d/config/vrfs/%d/interfaces/%d/wireguard-peers/%d", routerID, vrfID, interfaceID, wireguardPeerID)

	resp, err := c.put(path, req)
	if err != nil {
		return nil, fmt.Errorf("failed to update wireguard peer %d on interface %d in VRF %d on router %d: %w", wireguardPeerID, interfaceID, vrfID, routerID, err)
	}

	var updateResp UpdateRouterVRFInterfaceWireguardPeerResponse
	if err := json.Unmarshal(resp.Data, &updateResp); err != nil {
		return nil, fmt.Errorf("failed to unmarshal update wireguard peer response: %w", err)
	}

	return &updateResp, nil
}

func (c *V3Client) DeleteRouterVRFInterfaceWireguardPeer(routerID int, vrfID int, interfaceID int, wireguardPeerID int) error {
	path := fmt.Sprintf("/cloud-routing/routers/%d/config/vrfs/%d/interfaces/%d/wireguard-peers/%d", routerID, vrfID, interfaceID, wireguardPeerID)

	if _, err := c.del(path); err != nil {
		return fmt.Errorf("failed to delete wireguard peer %d on interface %d in VRF %d on router %d: %w", wireguardPeerID, interfaceID, vrfID, routerID, err)
	}

	return nil
}
