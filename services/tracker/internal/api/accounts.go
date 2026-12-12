package api

import (
	"context"
	"errors"
	"net/http"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/cortez117/BFG-list/services/tracker/internal/auth"
	"github.com/cortez117/BFG-list/services/tracker/internal/store"
)

const (
	sessionCookie   = "bfg_session"
	sessionLifetime = 30 * 24 * time.Hour

	minUsername = 3
	maxUsername = 30
	minPassword = 8
)

var validUsername = regexp.MustCompile(`^[A-Za-z0-9_.-]+$`)

// credentials is the body of both signing up and logging in.
type credentials struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

// signUp makes an account and logs it in.
func (h *handler) signUp(w http.ResponseWriter, r *http.Request) {
	var req credentials
	if !decodeJSON(w, r, &req) {
		return
	}
	req.Username = strings.TrimSpace(req.Username)
	if err := checkNewCredentials(req); err != nil {
		badRequest(w, err.Error())
		return
	}

	hash, err := auth.HashPassword(req.Password)
	if err != nil {
		h.serverError(w, r, err)
		return
	}
	user, err := h.store.SignUp(r.Context(), req.Username, hash)
	if errors.Is(err, store.ErrUsernameTaken) {
		writeError(w, http.StatusConflict, "conflict", "that username is taken")
		return
	}
	if err != nil {
		h.serverError(w, r, err)
		return
	}
	if !h.startSession(w, r, user) {
		return
	}
	writeJSON(w, http.StatusCreated, user)
}

// logIn checks a username and password and starts a session.
func (h *handler) logIn(w http.ResponseWriter, r *http.Request) {
	var req credentials
	if !decodeJSON(w, r, &req) {
		return
	}

	user, hash, err := h.store.UserForLogin(r.Context(), strings.TrimSpace(req.Username))
	if err != nil && !errors.Is(err, store.ErrNotFound) {
		h.serverError(w, r, err)
		return
	}
	// With no such user, hash is nil. CheckPassword still takes as long as usual,
	// and the answer is the same either way, so a stranger learns nothing about
	// which usernames exist.
	if !auth.CheckPassword(hash, req.Password) {
		writeError(w, http.StatusUnauthorized, "unauthorized", "wrong username or password")
		return
	}
	if !h.startSession(w, r, user) {
		return
	}
	writeJSON(w, http.StatusCreated, user)
}

// logOut ends the session, if there is one. It is fine to log out twice.
func (h *handler) logOut(w http.ResponseWriter, r *http.Request) {
	if cookie, err := r.Cookie(sessionCookie); err == nil {
		if err := h.store.DeleteSession(r.Context(), auth.HashToken(cookie.Value)); err != nil {
			h.serverError(w, r, err)
			return
		}
	}
	setSessionCookie(w, r, "", -1) // a negative MaxAge tells the browser to forget it
	w.WriteHeader(http.StatusNoContent)
}

// me says who is logged in.
func (h *handler) me(w http.ResponseWriter, r *http.Request) {
	user, err := h.currentUser(r)
	if errors.Is(err, store.ErrNotFound) {
		writeError(w, http.StatusUnauthorized, "unauthorized", "you are not logged in")
		return
	}
	if err != nil {
		h.serverError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, user)
}

// userKey is the context key under which requireLogin stores the user's id.
type userKey struct{}

// requireLogin wraps a handler so that it only runs for a logged-in user, and
// answers 401 otherwise. The handler finds out who it is with userID(r).
func (h *handler) requireLogin(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		user, err := h.currentUser(r)
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusUnauthorized, "unauthorized", "you are not logged in")
			return
		}
		if err != nil {
			h.serverError(w, r, err)
			return
		}
		next(w, r.WithContext(context.WithValue(r.Context(), userKey{}, user.ID)))
	}
}

// userID is the id of the logged-in user. It is only meaningful inside a handler
// wrapped by requireLogin; anywhere else it is 0, which owns nothing.
func userID(r *http.Request) int64 {
	id, _ := r.Context().Value(userKey{}).(int64)
	return id
}

// currentUser finds who the request's session cookie belongs to. It returns
// store.ErrNotFound if there is no cookie, or the session is unknown or expired.
func (h *handler) currentUser(r *http.Request) (store.User, error) {
	cookie, err := r.Cookie(sessionCookie)
	if err != nil {
		return store.User{}, store.ErrNotFound
	}
	return h.store.UserForSession(r.Context(), auth.HashToken(cookie.Value))
}

// startSession logs the user in: it stores a new session and sets the cookie. On
// failure it writes the error response itself and returns false.
func (h *handler) startSession(w http.ResponseWriter, r *http.Request, user store.User) bool {
	token, hash, err := auth.NewToken()
	if err == nil {
		err = h.store.CreateSession(r.Context(), user.ID, hash, time.Now().Add(sessionLifetime))
	}
	if err != nil {
		h.serverError(w, r, err)
		return false
	}
	setSessionCookie(w, r, token, int(sessionLifetime.Seconds()))
	return true
}

// setSessionCookie sends the token to the browser.
//   - HttpOnly keeps it out of reach of scripts on the page.
//   - SameSite=Lax stops the browser sending it with requests that other sites
//     cause, other than plain links, which is what defends against forged requests.
//   - Secure keeps it off plain HTTP. It is set behind HTTPS, where a proxy
//     reports the original scheme in X-Forwarded-Proto.
func setSessionCookie(w http.ResponseWriter, r *http.Request, token string, maxAge int) {
	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookie,
		Value:    token,
		Path:     "/",
		MaxAge:   maxAge,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Secure:   r.TLS != nil || r.Header.Get("X-Forwarded-Proto") == "https",
	})
}

// checkNewCredentials applies the rules for a new account. Logging in does not,
// so an account made under older rules can still get in.
func checkNewCredentials(c credentials) error {
	if n := utf8.RuneCountInString(c.Username); n < minUsername || n > maxUsername || !validUsername.MatchString(c.Username) {
		return inputError("username must be 3 to 30 letters, digits, dots, dashes or underscores")
	}
	// bcrypt looks at bytes, not characters.
	switch {
	case len(c.Password) < minPassword:
		return inputError("password must be at least 8 characters")
	case len(c.Password) > auth.MaxPasswordBytes:
		return inputError("password must be at most 72 bytes")
	}
	return nil
}
