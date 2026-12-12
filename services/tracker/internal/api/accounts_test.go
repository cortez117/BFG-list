package api

import (
	"context"
	"fmt"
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
	router, pool := newBareRouterAndDB(t)
	var gameID int64 // a game entered before there were accounts, so it belongs to user 1
	if err := pool.QueryRow(context.Background(), "INSERT INTO games (user_id, name) VALUES (1, 'Entered before accounts') RETURNING id").Scan(&gameID); err != nil {
		t.Fatal(err)
	}

	rec := send(t, router, http.MethodPost, "/api/users", adrian)

	user := decode[store.User](t, rec, http.StatusCreated)
	if user.ID != 1 || user.Username != "Adrian" {
		t.Errorf("user = %+v, want the seeded account, renamed", user)
	}
	var owner int64
	if err := pool.QueryRow(context.Background(), "SELECT user_id FROM games WHERE id = $1", gameID).Scan(&owner); err != nil || owner != 1 {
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
	router, pool := newBareRouterAndDB(t)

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
	router, _ := newBareRouterAndDB(t)
	req := httptest.NewRequest(http.MethodPost, "/api/users", strings.NewReader(adrian))
	req.Header.Set("X-Forwarded-Proto", "https")
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if !sessionOf(t, rec).Secure {
		t.Error("the cookie is not Secure behind HTTPS")
	}
}

func TestSignUpRejectsBadInput(t *testing.T) {
	router, pool := newBareRouterAndDB(t)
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
	router, _ := newBareRouterAndDB(t)
	send(t, router, http.MethodPost, "/api/users", adrian)

	for _, name := range []string{"Adrian", "adrian", "ADRIAN"} {
		rec := send(t, router, http.MethodPost, "/api/users", `{"username": "`+name+`", "password": "long enough pw"}`)

		if body := decode[errorBody](t, rec, http.StatusConflict); body.Error.Code != "conflict" {
			t.Errorf("%s: code = %q", name, body.Error.Code)
		}
	}
}

func TestLogIn(t *testing.T) {
	router, _ := newBareRouterAndDB(t)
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
	router, _ := newBareRouterAndDB(t)
	send(t, router, http.MethodPost, "/api/users", adrian)
	fresh, _ := newBareRouterAndDB(t) // here the seeded account still has no password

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
	router, pool := newBareRouterAndDB(t)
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
	router, pool := newBareRouterAndDB(t)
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
	router, _ := newBareRouterAndDB(t)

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

func TestEveryDataRouteNeedsALogin(t *testing.T) {
	router, _ := newBareRouterAndDB(t)

	// Every route of the API except health and the account routes. If a new
	// route is added without requireLogin, add it here and this test fails.
	for _, route := range []struct{ method, path string }{
		{http.MethodGet, "/api/playthroughs"},
		{http.MethodPost, "/api/playthroughs"},
		{http.MethodGet, "/api/playthroughs/1"},
		{http.MethodPatch, "/api/playthroughs/1"},
		{http.MethodDelete, "/api/playthroughs/1"},
		{http.MethodGet, "/api/playthroughs/1/notes"},
		{http.MethodPost, "/api/playthroughs/1/notes"},
		{http.MethodPatch, "/api/playthroughs/1/notes/1"},
		{http.MethodDelete, "/api/playthroughs/1/notes/1"},
		{http.MethodGet, "/api/games"},
		{http.MethodPost, "/api/games"},
		{http.MethodGet, "/api/games/search?q=zelda"},
		{http.MethodGet, "/api/games/1"},
		{http.MethodPatch, "/api/games/1"},
		{http.MethodDelete, "/api/games/1"},
		{http.MethodGet, "/api/genres"},
		{http.MethodGet, "/api/platforms"},
		{http.MethodGet, "/api/stats"},
	} {
		t.Run(route.method+" "+route.path, func(t *testing.T) {
			rec := send(t, router, route.method, route.path, `{}`)

			body := decode[errorBody](t, rec, http.StatusUnauthorized)
			if body.Error.Code != "unauthorized" {
				t.Errorf("code = %q, want unauthorized", body.Error.Code)
			}
		})
	}

	// A cookie that is junk, or whose session is gone, is no better than none.
	junk := &http.Cookie{Name: sessionCookie, Value: "junk"}
	decode[errorBody](t, sendAs(t, router, junk, http.MethodGet, "/api/games", ""), http.StatusUnauthorized)

	// Health stays open.
	if rec := send(t, router, http.MethodGet, "/health", ""); rec.Code != http.StatusOK {
		t.Errorf("GET /health = %d, want 200", rec.Code)
	}
}

func TestLoggingOutLocksTheDataAgain(t *testing.T) {
	router, _ := newBareRouterAndDB(t)
	cookie := sessionOf(t, send(t, router, http.MethodPost, "/api/users", adrian))
	decode[[]store.Game](t, sendAs(t, router, cookie, http.MethodGet, "/api/games", ""), http.StatusOK)

	sendAs(t, router, cookie, http.MethodDelete, "/api/session", "")

	decode[errorBody](t, sendAs(t, router, cookie, http.MethodGet, "/api/games", ""), http.StatusUnauthorized)
}

// Two real accounts, each logged in with its own cookie, see only their own data.
func TestTwoAccountsSeeSeparateData(t *testing.T) {
	router, _ := newBareRouterAndDB(t)
	adrianCookie := sessionOf(t, send(t, router, http.MethodPost, "/api/users", adrian))
	beaCookie := sessionOf(t, send(t, router, http.MethodPost, "/api/users", bea))

	mine := decode[store.Game](t, sendAs(t, router, adrianCookie, http.MethodPost, "/api/games", `{"name": "Adrian's game"}`), http.StatusCreated)
	hers := decode[store.Game](t, sendAs(t, router, beaCookie, http.MethodPost, "/api/games", `{"name": "Bea's game"}`), http.StatusCreated)
	play := decode[store.Playthrough](t, sendAs(t, router, adrianCookie, http.MethodPost, "/api/playthroughs",
		fmt.Sprintf(`{"game_id": %d, "status": "playing"}`, mine.ID)), http.StatusCreated)

	for _, c := range []struct {
		name   string
		cookie *http.Cookie
		want   int64
	}{{"adrian", adrianCookie, mine.ID}, {"bea", beaCookie, hers.ID}} {
		list := decode[[]store.Game](t, sendAs(t, router, c.cookie, http.MethodGet, "/api/games", ""), http.StatusOK)
		if len(list) != 1 || list[0].ID != c.want {
			t.Errorf("%s sees %+v, want only game %d", c.name, list, c.want)
		}
	}
	// Bea cannot reach Adrian's game or playthrough, by id, to read or change.
	for _, request := range []struct{ method, path, body string }{
		{http.MethodGet, fmt.Sprintf("/api/games/%d", mine.ID), ""},
		{http.MethodDelete, fmt.Sprintf("/api/games/%d", mine.ID), ""},
		{http.MethodGet, fmt.Sprintf("/api/playthroughs/%d", play.ID), ""},
		{http.MethodPatch, fmt.Sprintf("/api/playthroughs/%d", play.ID), `{"status": "dropped"}`},
		{http.MethodGet, fmt.Sprintf("/api/playthroughs/%d/notes", play.ID), ""},
	} {
		decode[errorBody](t, sendAs(t, router, beaCookie, request.method, request.path, request.body), http.StatusNotFound)
	}
	if playthroughs := decode[[]store.Playthrough](t, sendAs(t, router, beaCookie, http.MethodGet, "/api/playthroughs", ""), http.StatusOK); len(playthroughs) != 0 {
		t.Errorf("bea sees playthroughs %+v, want none", playthroughs)
	}
}
