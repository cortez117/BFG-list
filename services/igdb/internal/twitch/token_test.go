package twitch

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// fakeTwitch is a stand-in for Twitch's token endpoint. Each call hands out the
// next token: "token-1", "token-2" and so on, each lasting an hour.
func fakeTwitch(t *testing.T) (*TokenSource, *atomic.Int32) {
	t.Helper()
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, `{"access_token":"token-%d","expires_in":3600,"token_type":"bearer"}`, calls.Add(1))
	}))
	t.Cleanup(server.Close)
	return NewTokenSource("my-id", "my-secret", server.URL), &calls
}

func mustToken(t *testing.T, source *TokenSource) string {
	t.Helper()
	token, err := source.Token(context.Background())
	if err != nil {
		t.Fatalf("Token: %v", err)
	}
	return token
}

func TestTokenSendsCredentialsInTheBody(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.RawQuery != "" {
			t.Errorf("got %s with query %q, want POST with no query", r.Method, r.URL.RawQuery)
		}
		for name, want := range map[string]string{
			"client_id":     "my-id",
			"client_secret": "my-secret",
			"grant_type":    "client_credentials",
		} {
			if got := r.PostFormValue(name); got != want {
				t.Errorf("%s = %q, want %q", name, got, want)
			}
		}
		fmt.Fprint(w, `{"access_token":"abc","expires_in":3600}`)
	}))
	defer server.Close()

	if got := mustToken(t, NewTokenSource("my-id", "my-secret", server.URL)); got != "abc" {
		t.Errorf("token = %q, want abc", got)
	}
}

func TestTokenIsReusedUntilShortlyBeforeItExpires(t *testing.T) {
	source, calls := fakeTwitch(t)
	now := time.Date(2026, 12, 8, 12, 0, 0, 0, time.UTC)
	source.now = func() time.Time { return now }

	mustToken(t, source)
	now = now.Add(54 * time.Minute) // six minutes left
	if got := mustToken(t, source); got != "token-1" {
		t.Errorf("token = %q, want the first one again", got)
	}

	now = now.Add(time.Minute) // five minutes left
	if got := mustToken(t, source); got != "token-2" {
		t.Errorf("token = %q, want a new one", got)
	}
	if calls.Load() != 2 {
		t.Errorf("Twitch was asked %d times, want 2", calls.Load())
	}
}

func TestTokenIsFetchedOnceForManyRequestsAtOnce(t *testing.T) {
	source, calls := fakeTwitch(t)

	var wg sync.WaitGroup
	for range 20 {
		wg.Go(func() {
			if _, err := source.Token(context.Background()); err != nil {
				t.Errorf("Token: %v", err)
			}
		})
	}
	wg.Wait()

	if calls.Load() != 1 {
		t.Errorf("Twitch was asked %d times, want 1", calls.Load())
	}
}

func TestInvalidate(t *testing.T) {
	source, _ := fakeTwitch(t)
	first := mustToken(t, source)

	source.Invalidate(first)
	second := mustToken(t, source)
	if second == first {
		t.Fatal("got the rejected token again")
	}

	// A late complaint about the old token must not throw away the new one.
	source.Invalidate(first)
	if got := mustToken(t, source); got != second {
		t.Errorf("token = %q, want %q", got, second)
	}
}

func TestTokenWithoutCredentials(t *testing.T) {
	for _, source := range []*TokenSource{
		NewTokenSource("", "secret", "http://unused.invalid"),
		NewTokenSource("id", "", "http://unused.invalid"),
	} {
		if _, err := source.Token(context.Background()); !errors.Is(err, ErrNotConfigured) {
			t.Errorf("err = %v, want ErrNotConfigured", err)
		}
	}
}

func TestTokenFailures(t *testing.T) {
	tests := []struct {
		name   string
		status int
		body   string
		want   string
	}{
		{"bad credentials", 403, `{"message":"invalid client secret"}`, "status 403"},
		{"not JSON", 200, `<html>`, "read token response"},
		{"no token", 200, `{"expires_in":3600}`, "no token or lifetime"},
		{"no lifetime", 200, `{"access_token":"abc"}`, "no token or lifetime"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(tt.status)
				fmt.Fprint(w, tt.body)
			}))
			defer server.Close()

			_, err := NewTokenSource("my-id", "my-secret", server.URL).Token(context.Background())

			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("err = %v, want it to mention %q", err, tt.want)
			}
			if strings.Contains(err.Error(), "my-secret") {
				t.Error("the error gives away the secret")
			}
		})
	}
}

func TestTokenTriesAgainAfterAFailure(t *testing.T) {
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if calls.Add(1) == 1 {
			w.WriteHeader(http.StatusBadGateway)
			return
		}
		fmt.Fprint(w, `{"access_token":"abc","expires_in":3600}`)
	}))
	defer server.Close()
	source := NewTokenSource("my-id", "my-secret", server.URL)

	if _, err := source.Token(context.Background()); err == nil {
		t.Fatal("want an error the first time")
	}
	if got := mustToken(t, source); got != "abc" {
		t.Errorf("token = %q, want abc", got)
	}
}

// TestLiveToken checks your real credentials against the real Twitch. It only
// runs when asked for, so ordinary test runs need no network or secrets:
//
//	docker compose run --rm -e TWITCH_LIVE=1 igdb-test
func TestLiveToken(t *testing.T) {
	if os.Getenv("TWITCH_LIVE") == "" {
		t.Skip("set TWITCH_LIVE=1 to check the real credentials")
	}
	source := NewTokenSource(os.Getenv("TWITCH_CLIENT_ID"), os.Getenv("TWITCH_CLIENT_SECRET"), DefaultTokenURL)

	// Do not print the token: it is a secret too.
	if _, err := source.Token(context.Background()); err != nil {
		t.Fatalf("Twitch did not accept the credentials: %v", err)
	}
}
