// Package twitch gets the access token that IGDB requires. IGDB belongs to Twitch,
// so Twitch is where an application proves who it is.
package twitch

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

// DefaultTokenURL is Twitch's token endpoint.
const DefaultTokenURL = "https://id.twitch.tv/oauth2/token"

// refreshEarly is how long before it expires a token is replaced, so that one is
// never sent to IGDB just as it stops working.
const refreshEarly = 5 * time.Minute

// ErrNotConfigured means the client ID or secret is missing.
var ErrNotConfigured = errors.New("twitch: TWITCH_CLIENT_ID and TWITCH_CLIENT_SECRET are not set")

// TokenSource hands out a valid access token, asking Twitch for a new one only
// when it has to. It is safe to use from several requests at once.
type TokenSource struct {
	clientID     string
	clientSecret string
	tokenURL     string
	client       *http.Client
	now          func() time.Time // replaced in tests, to move time forward

	// mu guards the two fields below it.
	mu        sync.Mutex
	token     string
	refreshAt time.Time
}

// NewTokenSource returns a source for the application with these credentials.
func NewTokenSource(clientID, clientSecret, tokenURL string) *TokenSource {
	return &TokenSource{
		clientID:     clientID,
		clientSecret: clientSecret,
		tokenURL:     tokenURL,
		client:       &http.Client{Timeout: 10 * time.Second},
		now:          time.Now,
	}
}

// Token returns the current token, fetching one first if there is none or it is
// about to expire.
func (s *TokenSource) Token(ctx context.Context) (string, error) {
	if s.clientID == "" || s.clientSecret == "" {
		return "", ErrNotConfigured
	}

	// Holding the lock while fetching means that when many requests arrive at
	// once, one asks Twitch and the others wait for its answer.
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.token != "" && s.now().Before(s.refreshAt) {
		return s.token, nil
	}

	token, lifetime, err := s.fetch(ctx)
	if err != nil {
		return "", err
	}
	s.token = token
	s.refreshAt = s.now().Add(lifetime - refreshEarly)
	return token, nil
}

// Invalidate forgets a token that IGDB has rejected, so the next call to Token
// fetches a new one. If the token has already been replaced, nothing happens.
func (s *TokenSource) Invalidate(rejected string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.token == rejected {
		s.token = ""
	}
}

// fetch asks Twitch for a new token using the client credentials flow: the
// application signs in as itself, with no user involved.
func (s *TokenSource) fetch(ctx context.Context) (string, time.Duration, error) {
	// The credentials go in the body, not the address, because addresses end up
	// in logs and error messages.
	form := url.Values{
		"client_id":     {s.clientID},
		"client_secret": {s.clientSecret},
		"grant_type":    {"client_credentials"},
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, s.tokenURL, strings.NewReader(form.Encode()))
	if err != nil {
		return "", 0, fmt.Errorf("twitch: build token request: %w", err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	res, err := s.client.Do(req)
	if err != nil {
		return "", 0, fmt.Errorf("twitch: request token: %w", err)
	}
	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		// The status is enough to act on: 400 or 403 means bad credentials.
		return "", 0, fmt.Errorf("twitch: request token: status %d", res.StatusCode)
	}

	var body struct {
		AccessToken string `json:"access_token"`
		ExpiresIn   int    `json:"expires_in"` // seconds
	}
	if err := json.NewDecoder(res.Body).Decode(&body); err != nil {
		return "", 0, fmt.Errorf("twitch: read token response: %w", err)
	}
	if body.AccessToken == "" || body.ExpiresIn <= 0 {
		return "", 0, errors.New("twitch: token response has no token or lifetime")
	}
	return body.AccessToken, time.Duration(body.ExpiresIn) * time.Second, nil
}
