package handler

// Integration tests for Google and GitHub sign-in (PRD accounts) against a
// real Postgres, as auth_test.go, and a fake provider served by httptest.

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/checkmeup/checkmeup/internal/config"
)

// fakeProvider serves the token and user endpoints of both providers, saying
// whatever the test sets about the person signing in.
type fakeProvider struct {
	srv          *httptest.Server
	user         providerUser
	sawVerifier  bool
	githubUserID int64
}

func newFakeProvider(t *testing.T) *fakeProvider {
	t.Helper()
	fp := &fakeProvider{}
	mux := http.NewServeMux()
	mux.HandleFunc("/token", func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()
		fp.sawVerifier = r.PostForm.Get("code_verifier") != ""
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"access_token":"tok","token_type":"Bearer"}`))
	})
	mux.HandleFunc("/userinfo", func(w http.ResponseWriter, _ *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"sub": fp.user.ID, "email": fp.user.Email, "email_verified": fp.user.EmailVerified,
		})
	})
	mux.HandleFunc("/user", func(w http.ResponseWriter, _ *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{"id": fp.githubUserID})
	})
	mux.HandleFunc("/user/emails", func(w http.ResponseWriter, _ *http.Request) {
		_ = json.NewEncoder(w).Encode([]map[string]any{
			{"email": "old@example.com", "primary": false, "verified": true},
			{"email": fp.user.Email, "primary": true, "verified": fp.user.EmailVerified},
		})
	})
	fp.srv = httptest.NewServer(mux)
	t.Cleanup(fp.srv.Close)
	return fp
}

func testOAuthHandler(t *testing.T, fp *fakeProvider) (*AuthHandler, *pgxpool.Pool) {
	t.Helper()
	h, pool := testAuthHandler(t)
	h.cfg = &config.Config{
		Env: "development", JWTSecret: testJWTSecret,
		JWTAccessTTL: 15 * time.Minute, JWTRefreshTTL: 7 * 24 * time.Hour,
		AppURL:         "http://localhost:5173",
		GoogleClientID: "gid", GoogleClientSecret: "gsecret",
		GitHubClientID: "hid", GitHubClientSecret: "hsecret",
	}
	u := fp.srv.URL
	h.oauth = buildOAuthProviders(h.cfg, oauthEndpoints{
		GoogleAuth: u + "/auth", GoogleToken: u + "/token", GoogleUserinfo: u + "/userinfo",
		GitHubAuth: u + "/auth", GitHubToken: u + "/token", GitHubAPI: u,
	})
	return h, pool
}

func withProvider(r *http.Request, provider string) *http.Request {
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("provider", provider)
	return r.WithContext(context.WithValue(r.Context(), chi.RouteCtxKey, rctx))
}

// startOAuth runs the start step and returns the state cookie and the state
// sent to the provider.
func startOAuth(t *testing.T, h *AuthHandler, provider, query string) (*http.Cookie, string) {
	t.Helper()
	w := httptest.NewRecorder()
	h.OAuthStart(w, withProvider(httptest.NewRequest(http.MethodGet, "/api/v1/auth/oauth/"+provider+"/start?"+query, http.NoBody), provider))
	if w.Code != http.StatusFound {
		t.Fatalf("start: got %d, want 302", w.Code)
	}
	loc, err := url.Parse(w.Header().Get("Location"))
	if err != nil {
		t.Fatalf("start location: %v", err)
	}
	if loc.Query().Get("code_challenge") == "" || loc.Query().Get("code_challenge_method") != "S256" {
		t.Fatalf("start: no PKCE challenge in %s", loc)
	}
	c := findCookie(w, oauthStateCookie)
	if c == nil {
		t.Fatal("start: no state cookie")
	}
	return c, loc.Query().Get("state")
}

func callback(h *AuthHandler, provider, query string, cookie *http.Cookie) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodGet, "/api/v1/auth/oauth/"+provider+"/callback?"+query, http.NoBody)
	if cookie != nil {
		req.AddCookie(cookie)
	}
	w := httptest.NewRecorder()
	h.OAuthCallback(w, withProvider(req, provider))
	return w
}

// signInWith runs the whole round trip and returns the callback's response.
func signInWith(t *testing.T, h *AuthHandler, provider, startQuery string) *httptest.ResponseRecorder {
	t.Helper()
	cookie, state := startOAuth(t, h, provider, startQuery)
	return callback(h, provider, url.Values{"code": {"c"}, "state": {state}}.Encode(), cookie)
}

func location(t *testing.T, w *httptest.ResponseRecorder) *url.URL {
	t.Helper()
	if w.Code != http.StatusFound {
		t.Fatalf("got %d, want 302: %s", w.Code, w.Body.String())
	}
	u, err := url.Parse(w.Header().Get("Location"))
	if err != nil {
		t.Fatalf("location: %v", err)
	}
	return u
}

func cleanupUserByEmail(t *testing.T, pool *pgxpool.Pool, email string) {
	t.Helper()
	t.Cleanup(func() {
		_, _ = pool.Exec(context.Background(),
			"DELETE FROM orgs WHERE id IN (SELECT org_id FROM users WHERE email = $1)", email)
	})
}

func TestOAuthStart(t *testing.T) {
	fp := newFakeProvider(t)
	h, _ := testOAuthHandler(t, fp)

	t.Run("sets a Lax state cookie and sends the visitor to the provider", func(t *testing.T) {
		cookie, state := startOAuth(t, h, "google", "")
		if cookie.SameSite != http.SameSiteLaxMode || !cookie.HttpOnly {
			t.Fatalf("state cookie: SameSite=%v HttpOnly=%v, want Lax and HttpOnly", cookie.SameSite, cookie.HttpOnly)
		}
		if state == "" {
			t.Fatal("no state sent to the provider")
		}
	})

	t.Run("unknown provider is 404", func(t *testing.T) {
		w := httptest.NewRecorder()
		h.OAuthStart(w, withProvider(httptest.NewRequest(http.MethodGet, "/x", http.NoBody), "facebook"))
		if w.Code != http.StatusNotFound {
			t.Fatalf("got %d, want 404", w.Code)
		}
	})
}

func TestOAuthProviders(t *testing.T) {
	t.Run("lists only the providers with a client ID and secret", func(t *testing.T) {
		h, _ := testAuthHandler(t)
		h.oauth = buildOAuthProviders(&config.Config{GitHubClientID: "id", GitHubClientSecret: "s"}, defaultOAuthEndpoints)
		w := httptest.NewRecorder()
		h.OAuthProviders(w, httptest.NewRequest(http.MethodGet, "/", http.NoBody))
		got := decodeBody[map[string][]string](t, w)["providers"]
		if len(got) != 1 || got[0] != "github" {
			t.Fatalf("providers = %v, want [github]", got)
		}
	})
}

func TestOAuthCallback(t *testing.T) {
	fp := newFakeProvider(t)
	h, pool := testOAuthHandler(t, fp)
	ctx := context.Background()

	t.Run("a new visitor gets an account with no password and goes past the terms page", func(t *testing.T) {
		email := testEmail(t)
		cleanupUserByEmail(t, pool, email)
		fp.user = providerUser{ID: uuid.NewString(), Email: strings.ToUpper(email), EmailVerified: true}

		w := signInWith(t, h, "google", "monitor=uptime&target=https%3A%2F%2Fexample.com")
		loc := location(t, w)
		if loc.Path != "/auth/complete" || loc.Query().Get("new") != "google" || loc.Query().Get("via") != "google" ||
			loc.Query().Get("monitor") != "uptime" || loc.Query().Get("target") != "https://example.com" {
			t.Fatalf("redirect = %s, want /auth/complete with new=google and the hand-off", loc)
		}
		if findCookie(w, "access_token") == nil || findCookie(w, "refresh_token") == nil {
			t.Fatal("no session cookies")
		}
		if !fp.sawVerifier {
			t.Fatal("token exchange sent no PKCE verifier")
		}
		user, err := h.queries.GetUserByEmail(ctx, email)
		if err != nil {
			t.Fatalf("user not created: %v", err)
		}
		if user.PasswordHash != "" || user.TermsVersion.Valid {
			t.Fatalf("new user: password %q, terms %v; want none of either", user.PasswordHash, user.TermsVersion)
		}
		if !toUserResponse(user).NeedsTermsAcceptance {
			t.Fatal("new provider user doesn't need terms acceptance")
		}
	})

	t.Run("a verified email that matches an account links it and removes its password", func(t *testing.T) {
		su := signUpTestUser(t, h, pool)
		fp.githubUserID = time.Now().UnixNano()
		fp.user = providerUser{Email: su.email, EmailVerified: true}

		loc := location(t, signInWith(t, h, "github", ""))
		if loc.Path != "/auth/complete" || loc.Query().Get("new") != "" {
			t.Fatalf("redirect = %s, want /auth/complete without new", loc)
		}
		user, _ := h.queries.GetUserByEmail(ctx, su.email)
		if user.PasswordHash != "" {
			t.Fatal("password kept after linking")
		}
		var sessions int
		_ = pool.QueryRow(ctx, "SELECT count(*) FROM refresh_tokens WHERE user_id = $1 AND token_hash = $2",
			user.ID, hashToken(su.refresh.Value)).Scan(&sessions)
		if sessions != 0 {
			t.Fatal("the session from before linking still works")
		}
		w := doJSON(t, h.SignIn, http.MethodPost, "/api/v1/auth/sign-in", signInRequest{Email: su.email, Password: su.password})
		if w.Code != http.StatusUnauthorized {
			t.Fatalf("password sign-in after linking: got %d, want 401", w.Code)
		}
	})

	t.Run("a linked provider finds its account by ID after the email changes", func(t *testing.T) {
		email := testEmail(t)
		cleanupUserByEmail(t, pool, email)
		id := uuid.NewString()
		fp.user = providerUser{ID: id, Email: email, EmailVerified: true}
		location(t, signInWith(t, h, "google", ""))

		fp.user = providerUser{ID: id, Email: "changed-" + email, EmailVerified: false}
		loc := location(t, signInWith(t, h, "google", ""))
		if loc.Path != "/auth/complete" || loc.Query().Get("new") != "" {
			t.Fatalf("redirect = %s, want the existing account", loc)
		}
	})

	t.Run("no verified email signs nobody in and creates nothing", func(t *testing.T) {
		email := testEmail(t)
		cleanupUserByEmail(t, pool, email)
		fp.user = providerUser{ID: uuid.NewString(), Email: email, EmailVerified: false}

		w := signInWith(t, h, "google", "")
		loc := location(t, w)
		if loc.Path != "/sign-in" || loc.Query().Get("oauth_error") != oauthErrNoVerifiedEmail {
			t.Fatalf("redirect = %s, want sign-in with no_verified_email", loc)
		}
		if findCookie(w, "access_token") != nil {
			t.Fatal("session cookies set")
		}
		if _, err := h.queries.GetUserByEmail(ctx, email); err == nil {
			t.Fatal("user created")
		}
	})

	t.Run("an email whose account has another ID from the same provider is refused", func(t *testing.T) {
		email := testEmail(t)
		cleanupUserByEmail(t, pool, email)
		fp.user = providerUser{ID: uuid.NewString(), Email: email, EmailVerified: true}
		location(t, signInWith(t, h, "google", ""))

		fp.user = providerUser{ID: uuid.NewString(), Email: email, EmailVerified: true}
		loc := location(t, signInWith(t, h, "google", ""))
		if loc.Query().Get("oauth_error") != oauthErrConflict {
			t.Fatalf("redirect = %s, want identity_conflict", loc)
		}
	})

	t.Run("a bad, missing or expired state and a provider error sign nobody in", func(t *testing.T) {
		fp.user = providerUser{ID: uuid.NewString(), Email: testEmail(t), EmailVerified: true}
		cookie, state := startOAuth(t, h, "google", "")
		expired, _ := h.signState(oauthState{Provider: "google", State: "s", Verifier: "v"}, time.Now().Add(-11*time.Minute))
		cases := map[string]*httptest.ResponseRecorder{
			"wrong state":    callback(h, "google", "code=c&state=other", cookie),
			"no cookie":      callback(h, "google", "code=c&state="+state, nil),
			"expired":        callback(h, "google", "code=c&state=s", &http.Cookie{Name: oauthStateCookie, Value: expired}),
			"other provider": callback(h, "github", "code=c&state="+state, cookie),
			"cancelled":      callback(h, "google", "error=access_denied&state="+state, cookie),
		}
		for name, w := range cases {
			loc := location(t, w)
			if loc.Path != "/sign-in" || loc.Query().Get("oauth_error") != oauthErrFailed || findCookie(w, "access_token") != nil {
				t.Errorf("%s: redirect = %s, want sign-in with failed and no session", name, loc)
			}
		}
	})
}

func TestOAuthFailReturnsToStartingPage(t *testing.T) {
	fp := newFakeProvider(t)
	h, _ := testOAuthHandler(t, fp)

	t.Run("a cancelled sign-up goes back to sign-up with its hand-off", func(t *testing.T) {
		cookie, state := startOAuth(t, h, "github", "from=sign-up&plan=solo&monitor=ssl&target=example.com")
		loc := location(t, callback(h, "github", "error=access_denied&state="+state, cookie))
		q := loc.Query()
		if loc.Path != "/sign-up" || q.Get("oauth_error") != oauthErrFailed || q.Get("provider") != "github" ||
			q.Get("plan") != "solo" || q.Get("monitor") != "ssl" || q.Get("target") != "example.com" {
			t.Fatalf("redirect = %s, want /sign-up with the error and the hand-off", loc)
		}
	})

	t.Run("a cancelled sign-in goes back to sign-in", func(t *testing.T) {
		cookie, state := startOAuth(t, h, "google", "monitor=uptime&target=https%3A%2F%2Fa.com")
		loc := location(t, callback(h, "google", "error=access_denied&state="+state, cookie))
		if loc.Path != "/sign-in" || loc.Query().Get("target") != "https://a.com" {
			t.Fatalf("redirect = %s, want /sign-in with the hand-off", loc)
		}
	})
}

func TestFetchGitHubUser(t *testing.T) {
	t.Run("takes the primary email, not another verified one", func(t *testing.T) {
		fp := newFakeProvider(t)
		fp.githubUserID = 42
		fp.user = providerUser{Email: "primary@example.com", EmailVerified: false}
		pu, err := fetchGitHubUser(context.Background(), fp.srv.Client(), fp.srv.URL)
		if err != nil {
			t.Fatal(err)
		}
		if pu.ID != "42" || pu.Email != "primary@example.com" || pu.EmailVerified {
			t.Fatalf("got %+v, want id 42 and the unverified primary email", pu)
		}
	})
}
