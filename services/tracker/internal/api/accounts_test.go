package api

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/cortez117/BFG-list/services/tracker/internal/store"
)

const (
	adrian = `{"username": "Adrian", "password": "hunter2hunter2"}`
	bea    = `{"username": "bea_1", "password": "another long one"}`
)

// sendAs makes a request that carries a session cookie, if one is given.
func sendAs(t *testing.T, router http.Handler, cookie *http.Cookie, method, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if cookie != nil {
		req.AddCookie(cookie)
	}
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	return rec
}

// sessionOf returns the session cookie a response set.
func sessionOf(t *testing.T, rec *httptest.ResponseRecorder) *http.Cookie {
	t.Helper()
	for _, cookie := range rec.Result().Cookies() {
		if cookie.Name == sessionCookie {
			return cookie
		}
	}
	t.Fatalf("no %s cookie in the response; headers: %v", sessionCookie, rec.Header())
	return nil
}

func TestFirstSignUpTakesOverTheSeededAccount(t *testing.T) {
	router, pool := newTestRouterAndDB(t)
	game := createTestGame(t, router, `{"name": "Entered before accounts"}`) // belongs to user 1

	rec := send(t, router, http.MethodPost, "/api/users", adrian)

	user := decode[store.User](t, rec, http.StatusCreated)
	if user.ID != 1 || user.Username != "Adrian" {
		t.Errorf("user = %+v, want the seeded account, renamed", user)
	}
	var owner int64
	if err := pool.QueryRow(context.Background(), "SELECT user_id FROM games WHERE id = $1", game.ID).Scan(&owner); err != nil || owner != 1 {
		t.Errorf("the game's owner = %d, %v, want 1", owner, err)
	}
	if got := countRows(t, pool, "users"); got != 1 {
		t.Errorf("%d users, want 1", got)
	}

	// The second person gets an account of their own.
	second := decode[store.User](t, send(t, router, http.MethodPost, "/api/users", bea), http.StatusCreated)
	if second.ID != 2 {
		t.Errorf("second user id = %d, want 2", second.ID)
	}
}

func TestSignUpStartsASession(t *testing.T) {
	router, pool := newTestRouterAndDB(t)

	rec := send(t, router, http.MethodPost, "/api/users", adrian)
	cookie := sessionOf(t, rec)

	if !cookie.HttpOnly || cookie.SameSite != http.SameSiteLaxMode || cookie.Path != "/" || cookie.MaxAge <= 0 {
		t.Errorf("cookie = %+v", cookie)
	}
	if cookie.Secure {
		t.Error("the cookie is Secure on plain HTTP, so a browser would drop it")
	}
	me := decode[store.User](t, sendAs(t, router, cookie, http.MethodGet, "/api/users/me", ""), http.StatusOK)
	if me.Username != "Adrian" {
		t.Errorf("me = %+v", me)
	}

	// Only hashes are stored: of the password, and of the token.
	var hash string
	var tokenLength int
	ctx := context.Background()
	if err := pool.QueryRow(ctx, "SELECT password_hash FROM users WHERE id = 1").Scan(&hash); err != nil ||
		!strings.HasPrefix(hash, "$2") || strings.Contains(hash, "hunter2") {
		t.Errorf("password_hash = %q, %v", hash, err)
	}
	if err := pool.QueryRow(ctx, "SELECT length(token_hash) FROM sessions").Scan(&tokenLength); err != nil || tokenLength != 32 {
		t.Errorf("token_hash length = %d, %v, want a 32 byte SHA-256", tokenLength, err)
	}
	if strings.Contains(rec.Body.String(), "password") {
		t.Errorf("the response mentions the password: %s", rec.Body)
	}
}

func TestSessionCookieIsSecureBehindHTTPS(t *testing.T) {
	router := newTestRouter(t)
	req := httptest.NewRequest(http.MethodPost, "/api/users", strings.NewReader(adrian))
	req.Header.Set("X-Forwarded-Proto", "https")
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if !sessionOf(t, rec).Secure {
		t.Error("the cookie is not Secure behind HTTPS")
	}
}

func TestSignUpRejectsBadInput(t *testing.T) {
	router, pool := newTestRouterAndDB(t)
	send(t, router, http.MethodPost, "/api/users", adrian)

	for name, tt := range map[string]struct{ body, want string }{
		"short name":     {`{"username": "ab", "password": "long enough pw"}`, "username must be"},
		"long name":      {`{"username": "` + strings.Repeat("a", 31) + `", "password": "long enough pw"}`, "username must be"},
		"odd characters": {`{"username": "a b!", "password": "long enough pw"}`, "username must be"},
		"no name":        {`{"password": "long enough pw"}`, "username must be"},
		"short password": {`{"username": "carol", "password": "short"}`, "at least 8"},
		"no password":    {`{"username": "carol"}`, "at least 8"},
		"long password":  {`{"username": "carol", "password": "` + strings.Repeat("a", 73) + `"}`, "at most 72"},
		"extra field":    {`{"username": "carol", "password": "long enough pw", "admin": true}`, "unknown field"},
	} {
		t.Run(name, func(t *testing.T) {
			body := decode[errorBody](t, send(t, router, http.MethodPost, "/api/users", tt.body), http.StatusBadRequest)
			if !strings.Contains(body.Error.Message, tt.want) {
				t.Errorf("message = %q, want it to mention %q", body.Error.Message, tt.want)
			}
		})
	}
	if got := countRows(t, pool, "users"); got != 1 {
		t.Errorf("%d users, want only the first", got)
	}
}

func TestUsernamesAreUniqueIgnoringCapitals(t *testing.T) {
	router := newTestRouter(t)
	send(t, router, http.MethodPost, "/api/users", adrian)

	for _, name := range []string{"Adrian", "adrian", "ADRIAN"} {
		rec := send(t, router, http.MethodPost, "/api/users", `{"username": "`+name+`", "password": "long enough pw"}`)

		if body := decode[errorBody](t, rec, http.StatusConflict); body.Error.Code != "conflict" {
			t.Errorf("%s: code = %q", name, body.Error.Code)
		}
	}
}

func TestLogIn(t *testing.T) {
	router := newTestRouter(t)
	signedUp := sessionOf(t, send(t, router, http.MethodPost, "/api/users", adrian))

	rec := send(t, router, http.MethodPost, "/api/session", `{"username": " adrian ", "password": "hunter2hunter2"}`)

	user := decode[store.User](t, rec, http.StatusCreated)
	cookie := sessionOf(t, rec)
	if user.Username != "Adrian" || cookie.Value == signedUp.Value {
		t.Errorf("user = %+v; each login must get its own token", user)
	}
	decode[store.User](t, sendAs(t, router, cookie, http.MethodGet, "/api/users/me", ""), http.StatusOK)
}

func TestLogInFailuresAllLookTheSame(t *testing.T) {
	router := newTestRouter(t)
	send(t, router, http.MethodPost, "/api/users", adrian)
	fresh := newTestRouter(t) // here the seeded account still has no password

	var bodies []string
	for _, attempt := range []struct {
		router http.Handler
		body   string
	}{
		{router, `{"username": "Adrian", "password": "the wrong one"}`},
		{router, `{"username": "nobody", "password": "hunter2hunter2"}`},
		{fresh, `{"username": "default", "password": ""}`},
		{fresh, `{"username": "default", "password": "anything"}`},
	} {
		rec := send(t, attempt.router, http.MethodPost, "/api/session", attempt.body)
		decode[errorBody](t, rec, http.StatusUnauthorized)
		if len(rec.Result().Cookies()) != 0 {
			t.Error("a failed login set a cookie")
		}
		bodies = append(bodies, rec.Body.String())
	}
	for _, body := range bodies {
		if body != bodies[0] {
			t.Errorf("answers differ, which tells a stranger something:\n%s\n%s", bodies[0], body)
		}
	}
}

func TestLogOut(t *testing.T) {
	router, pool := newTestRouterAndDB(t)
	cookie := sessionOf(t, send(t, router, http.MethodPost, "/api/users", adrian))

	rec := sendAs(t, router, cookie, http.MethodDelete, "/api/session", "")

	if rec.Code != http.StatusNoContent || sessionOf(t, rec).MaxAge >= 0 {
		t.Errorf("got %d, cookie %+v; the cookie must be cleared", rec.Code, sessionOf(t, rec))
	}
	// The old token is dead on the server too, not only forgotten by the browser.
	decode[errorBody](t, sendAs(t, router, cookie, http.MethodGet, "/api/users/me", ""), http.StatusUnauthorized)
	if got := countRows(t, pool, "sessions"); got != 0 {
		t.Errorf("%d sessions left, want 0", got)
	}
	// Logging out when already logged out is fine.
	if rec := send(t, router, http.MethodDelete, "/api/session", ""); rec.Code != http.StatusNoContent {
		t.Errorf("logging out twice = %d", rec.Code)
	}
}

func TestSessionsExpire(t *testing.T) {
	router, pool := newTestRouterAndDB(t)
	cookie := sessionOf(t, send(t, router, http.MethodPost, "/api/users", adrian))

	execSQL(t, pool, "UPDATE sessions SET expires_at = now() - interval '1 second'")

	decode[errorBody](t, sendAs(t, router, cookie, http.MethodGet, "/api/users/me", ""), http.StatusUnauthorized)
	// The next login clears the dead session away.
	send(t, router, http.MethodPost, "/api/session", adrian)
	if got := countRows(t, pool, "sessions"); got != 1 {
		t.Errorf("%d sessions, want only the new one", got)
	}
}

func TestMeNeedsALogin(t *testing.T) {
	router := newTestRouter(t)

	for name, cookie := range map[string]*http.Cookie{
		"no cookie":    nil,
		"junk cookie":  {Name: sessionCookie, Value: "junk"},
		"empty cookie": {Name: sessionCookie, Value: ""},
	} {
		t.Run(name, func(t *testing.T) {
			body := decode[errorBody](t, sendAs(t, router, cookie, http.MethodGet, "/api/users/me", ""), http.StatusUnauthorized)
			if body.Error.Code != "unauthorized" {
				t.Errorf("code = %q", body.Error.Code)
			}
		})
	}
}
