package gona

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
)

// KeySource supplies the API key for each request in place of a fixed key.
type KeySource interface {
	// Key returns the key to send. refused is the key the API just refused, or "" when there is none.
	Key(ctx context.Context, refused string) (string, error)
}

const keyHeader = "X-API-Key"

// SetKeyInHeader sends the key in the X-API-Key header instead of the key query parameter.
func (c *Client) SetKeyInHeader(on bool) {
	c.keyInHeader = on
}

// SetKeyInHeader sends the key in the X-API-Key header instead of the key query parameter.
func (c *V3Client) SetKeyInHeader(on bool) {
	c.keyInHeader = on
}

// SetKeySource makes the client take its key from ks on every request.
func (c *Client) SetKeySource(ks KeySource) {
	c.keySource = ks
}

// SetKeySource makes the client take its key from ks on every request.
func (c *V3Client) SetKeySource(ks KeySource) {
	c.keySource = ks
}

func (c *Client) currentKey(ctx context.Context, refused string) (string, error) {
	if c.keySource == nil {
		return c.apiKey, nil
	}
	return c.keySource.Key(ctx, refused)
}

func (c *V3Client) currentKey(ctx context.Context, refused string) (string, error) {
	if c.keySource == nil {
		return c.apiKey, nil
	}
	return c.keySource.Key(ctx, refused)
}

// keyRefused reports whether a response refused the API key.
func keyRefused(statusCode int, body []byte) bool {
	if statusCode != http.StatusUnauthorized && statusCode != http.StatusForbidden {
		return false
	}
	var r struct {
		Message string `json:"message"`
	}
	return json.Unmarshal(body, &r) == nil && r.Message == "Key is invalid"
}

// requestKey returns the key a request carries.
func requestKey(req *http.Request) string {
	if key := req.Header.Get(keyHeader); key != "" {
		return key
	}
	return req.URL.Query().Get("key")
}

// withKey returns a copy of req that sends key and a fresh copy of the body.
func withKey(req *http.Request, key string) (*http.Request, error) {
	retry := req.Clone(req.Context())
	if retry.Header.Get(keyHeader) != "" {
		retry.Header.Set(keyHeader, key)
	} else {
		parts := strings.Split(retry.URL.RawQuery, "&")
		for i, part := range parts {
			if strings.HasPrefix(part, "key=") {
				parts[i] = "key=" + key
			}
		}
		retry.URL.RawQuery = strings.Join(parts, "&")
	}
	if req.GetBody != nil {
		body, err := req.GetBody()
		if err != nil {
			return nil, err
		}
		retry.Body = body
	}
	return retry, nil
}
