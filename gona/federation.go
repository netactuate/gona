package gona

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

// Subject token types accepted by POST iam/federation/token.
const (
	FederationSubjectTokenTypeIDToken = "urn:ietf:params:oauth:token-type:id_token"
	FederationSubjectTokenTypeJWT     = "urn:ietf:params:oauth:token-type:jwt"
)

const federationGrantType = "urn:ietf:params:oauth:grant-type:token-exchange"

// FederationToken is an API token issued for a federated identity.
type FederationToken struct {
	AccessToken string
	ExpiresIn   time.Duration
}

// ExchangeFederationToken exchanges a token issued by a trusted identity provider for an API token.
func (c *Client) ExchangeFederationToken(ctx context.Context, subjectToken, subjectTokenType string) (*FederationToken, error) {
	rel, err := url.Parse("iam/federation/token")
	if err != nil {
		return nil, err
	}
	endpoint := c.endPoint.ResolveReference(rel)

	form := url.Values{}
	form.Set("grant_type", federationGrantType)
	form.Set("subject_token_type", subjectTokenType)
	form.Set("subject_token", subjectToken)

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint.String(), strings.NewReader(form.Encode()))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Accept", ContentType)
	req.Header.Set("User-Agent", c.userAgent)

	c.debugLog("making a POST request to %s", endpoint)
	resp, err := c.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("federation token exchange: %w", err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("federation token exchange: %w", err)
	}

	var r struct {
		Message string `json:"message"`
		Data    struct {
			AccessToken string `json:"access_token"`
			ExpiresIn   int    `json:"expires_in"`
		} `json:"data"`
	}
	decodeErr := json.Unmarshal(body, &r)
	c.debugLog("federation token exchange answered HTTP %d", resp.StatusCode)

	if !isHTTPSuccess(resp.StatusCode) {
		if decodeErr != nil || r.Message == "" {
			return nil, fmt.Errorf("federation token exchange refused: HTTP %d", resp.StatusCode)
		}
		return nil, fmt.Errorf("federation token exchange refused: HTTP %d: %s", resp.StatusCode, r.Message)
	}
	if decodeErr != nil || r.Data.AccessToken == "" || r.Data.ExpiresIn <= 0 {
		return nil, fmt.Errorf("federation token exchange: unexpected response (HTTP %d, %d bytes)", resp.StatusCode, len(body))
	}
	return &FederationToken{
		AccessToken: r.Data.AccessToken,
		ExpiresIn:   time.Duration(r.Data.ExpiresIn) * time.Second,
	}, nil
}

// SubjectTokenFunc returns a token from the trusted identity provider and its subject token type.
type SubjectTokenFunc func(ctx context.Context) (token, tokenType string, err error)

// FederationKeySource is a KeySource that exchanges a subject token for an API token and exchanges
// a new one shortly before it expires.
type FederationKeySource struct {
	client  *Client
	subject SubjectTokenFunc

	mu      sync.Mutex
	key     string
	refresh time.Time
	now     func() time.Time
}

// NewFederationKeySource returns a KeySource that exchanges tokens from subject at client.
func NewFederationKeySource(client *Client, subject SubjectTokenFunc) *FederationKeySource {
	return &FederationKeySource{client: client, subject: subject, now: time.Now}
}

// Key returns the current API token, exchanging a new one when it is due or refused.
func (s *FederationKeySource) Key(ctx context.Context, refused string) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.key != "" {
		if refused != "" && refused != s.key {
			return s.key, nil
		}
		if refused == "" && s.now().Before(s.refresh) {
			return s.key, nil
		}
	}

	subjectToken, subjectTokenType, err := s.subject(ctx)
	if err != nil {
		return "", err
	}
	issued := s.now()
	token, err := s.client.ExchangeFederationToken(ctx, subjectToken, subjectTokenType)
	if err != nil {
		return "", err
	}

	margin := token.ExpiresIn / 5
	if margin > 5*time.Minute {
		margin = 5 * time.Minute
	}
	s.key = token.AccessToken
	s.refresh = issued.Add(token.ExpiresIn - margin)
	return s.key, nil
}
