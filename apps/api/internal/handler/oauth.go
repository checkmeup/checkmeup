package handler

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/golang-jwt/jwt/v5"
	"github.com/jackc/pgx/v5"
	"golang.org/x/oauth2"

	"github.com/checkmeup/checkmeup/internal/config"
	"github.com/checkmeup/checkmeup/internal/db"
	"github.com/checkmeup/checkmeup/internal/respond"
)

// Google and GitHub sign-in (PRD accounts, ADR auth): the authorization code
// flow with PKCE, written on x/oauth2. The round trip to the provider carries
// a signed, short-lived, SameSite=Lax cookie with the state, the PKCE verifier
// and the sign-up's hand-off; the state it holds is this flow's CSRF guard.

const (
	oauthStateCookie   = "oauth_state"
	oauthStateTTL      = 10 * time.Minute
	oauthStateAudience = "oauth-state"
	maxHandoffLen      = 2048
)

// The codes the sign-in page turns into a message (SignInView).
const (
	oauthErrFailed          = "failed"
	oauthErrNoVerifiedEmail = "no_verified_email"
	oauthErrConflict        = "identity_conflict"
)

// providerUser is what a provider says about the person signing in.
type providerUser struct {
	ID            string
	Email         string
	EmailVerified bool
}

type oauthProvider struct {
	name  string // "google" or "github", as stored in user_identities
	label string // "Google" or "GitHub", for people
	conf  *oauth2.Config
	// fetchUser reads the person from the provider's API with an authorized client.
	fetchUser func(ctx context.Context, client *http.Client) (providerUser, error)
}

// oauthEndpoints are the providers' URLs, swapped for a fake provider in tests.
type oauthEndpoints struct {
	GoogleAuth, GoogleToken, GoogleUserinfo string
	GitHubAuth, GitHubToken, GitHubAPI      string
}

var defaultOAuthEndpoints = oauthEndpoints{
	GoogleAuth:     "https://accounts.google.com/o/oauth2/v2/auth",
	GoogleToken:    "https://oauth2.googleapis.com/token",
	GoogleUserinfo: "https://openidconnect.googleapis.com/v1/userinfo",
	GitHubAuth:     "https://github.com/login/oauth/authorize",
	GitHubToken:    "https://github.com/login/oauth/access_token",
	GitHubAPI:      "https://api.github.com",
}

// buildOAuthProviders returns the providers whose client ID and secret are set.
func buildOAuthProviders(cfg *config.Config, ep oauthEndpoints) map[string]*oauthProvider {
	providers := map[string]*oauthProvider{}
	callback := func(name string) string {
		return strings.TrimRight(cfg.AppURL, "/") + "/api/v1/auth/oauth/" + name + "/callback"
	}
	if cfg.GoogleClientID != "" && cfg.GoogleClientSecret != "" {
		providers["google"] = &oauthProvider{
			name:  "google",
			label: "Google",
			conf: &oauth2.Config{
				ClientID:     cfg.GoogleClientID,
				ClientSecret: cfg.GoogleClientSecret,
				Endpoint:     oauth2.Endpoint{AuthURL: ep.GoogleAuth, TokenURL: ep.GoogleToken},
				RedirectURL:  callback("google"),
				Scopes:       []string{"openid", "email"},
			},
			fetchUser: func(ctx context.Context, c *http.Client) (providerUser, error) {
				return fetchGoogleUser(ctx, c, ep.GoogleUserinfo)
			},
		}
	}
	if cfg.GitHubClientID != "" && cfg.GitHubClientSecret != "" {
		providers["github"] = &oauthProvider{
			name:  "github",
			label: "GitHub",
			conf: &oauth2.Config{
				ClientID:     cfg.GitHubClientID,
				ClientSecret: cfg.GitHubClientSecret,
				Endpoint:     oauth2.Endpoint{AuthURL: ep.GitHubAuth, TokenURL: ep.GitHubToken},
				RedirectURL:  callback("github"),
				Scopes:       []string{"user:email"},
			},
			fetchUser: func(ctx context.Context, c *http.Client) (providerUser, error) {
				return fetchGitHubUser(ctx, c, ep.GitHubAPI)
			},
		}
	}
	return providers
}

func getJSON(ctx context.Context, c *http.Client, url string, out any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, http.NoBody)
	if err != nil {
		return err
	}
	req.Header.Set("Accept", "application/json")
	resp, err := c.Do(req)
	if err != nil {
		return err
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("GET %s: status %d", url, resp.StatusCode)
	}
	return json.NewDecoder(resp.Body).Decode(out)
}

func fetchGoogleUser(ctx context.Context, c *http.Client, userinfoURL string) (providerUser, error) {
	var info struct {
		Sub           string `json:"sub"`
		Email         string `json:"email"`
		EmailVerified bool   `json:"email_verified"`
	}
	if err := getJSON(ctx, c, userinfoURL, &info); err != nil {
		return providerUser{}, err
	}
	if info.Sub == "" {
		return providerUser{}, errors.New("google userinfo has no sub")
	}
	return providerUser{ID: info.Sub, Email: info.Email, EmailVerified: info.EmailVerified}, nil
}

func fetchGitHubUser(ctx context.Context, c *http.Client, apiURL string) (providerUser, error) {
	var u struct {
		ID int64 `json:"id"`
	}
	if err := getJSON(ctx, c, apiURL+"/user", &u); err != nil {
		return providerUser{}, err
	}
	if u.ID == 0 {
		return providerUser{}, errors.New("github user has no id")
	}
	var emails []struct {
		Email    string `json:"email"`
		Primary  bool   `json:"primary"`
		Verified bool   `json:"verified"`
	}
	if err := getJSON(ctx, c, apiURL+"/user/emails", &emails); err != nil {
		return providerUser{}, err
	}
	pu := providerUser{ID: fmt.Sprint(u.ID)}
	for _, e := range emails {
		if e.Primary {
			pu.Email, pu.EmailVerified = e.Email, e.Verified
		}
	}
	return pu, nil
}

// oauthState is the signed content of the state cookie.
type oauthState struct {
	Provider string `json:"p"`
	State    string `json:"s"`
	Verifier string `json:"v"`
	Monitor  string `json:"m,omitempty"`
	Target   string `json:"t,omitempty"`
	Plan     string `json:"pl,omitempty"`
	// From is "sign-up" when the visitor started on the sign-up page, where a
	// failure sends them back; otherwise they go back to sign-in.
	From string `json:"f,omitempty"`
	jwt.RegisteredClaims
}

func (h *AuthHandler) signState(st oauthState, now time.Time) (string, error) {
	st.RegisteredClaims = jwt.RegisteredClaims{
		Audience:  jwt.ClaimStrings{oauthStateAudience},
		IssuedAt:  jwt.NewNumericDate(now),
		ExpiresAt: jwt.NewNumericDate(now.Add(oauthStateTTL)),
	}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, st).SignedString([]byte(h.cfg.JWTSecret))
}

func (h *AuthHandler) parseState(raw string) (oauthState, error) {
	var st oauthState
	_, err := jwt.ParseWithClaims(raw, &st, func(*jwt.Token) (any, error) {
		return []byte(h.cfg.JWTSecret), nil
	}, jwt.WithValidMethods([]string{"HS256"}), jwt.WithAudience(oauthStateAudience), jwt.WithExpirationRequired())
	return st, err
}

func randomToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

func (h *AuthHandler) setStateCookie(w http.ResponseWriter, value string, maxAge int) {
	// Secure everywhere but local dev over http, as the session cookies.
	http.SetCookie(w, &http.Cookie{ // nosemgrep: go.lang.security.audit.net.cookie-missing-secure.cookie-missing-secure
		Name:     oauthStateCookie,
		Value:    value,
		Path:     "/api/v1/auth/oauth/",
		MaxAge:   maxAge,
		HttpOnly: true,
		Secure:   !h.cfg.IsDev(),
		// Lax, not Strict: the callback is a top-level navigation from the
		// provider's site, on which a Strict cookie is never sent (ADR auth).
		SameSite: http.SameSiteLaxMode,
	})
}

func handoffParam(q url.Values, key string) string {
	v := q.Get(key)
	if len(v) > maxHandoffLen {
		return ""
	}
	return v
}

// OAuthProviders GET /api/v1/auth/providers lists the providers that are on,
// so the sign-in and sign-up pages show only their buttons.
func (h *AuthHandler) OAuthProviders(w http.ResponseWriter, _ *http.Request) {
	names := []string{}
	for _, name := range []string{"google", "github"} {
		if _, ok := h.oauth[name]; ok {
			names = append(names, name)
		}
	}
	respond.JSON(w, http.StatusOK, map[string][]string{"providers": names})
}

// OAuthStart GET /api/v1/auth/oauth/{provider}/start sends the visitor to the
// provider, carrying the sign-up's hand-off (monitor, target, plan) in the
// signed state cookie.
func (h *AuthHandler) OAuthStart(w http.ResponseWriter, r *http.Request) {
	p, ok := h.oauth[chi.URLParam(r, "provider")]
	if !ok {
		respond.Error(w, http.StatusNotFound, "unknown sign-in provider", "not_found")
		return
	}
	state, err := randomToken()
	if err != nil {
		respond.Error(w, http.StatusInternalServerError, "internal error", "internal_error")
		return
	}
	q := r.URL.Query()
	st := oauthState{
		Provider: p.name,
		State:    state,
		Verifier: oauth2.GenerateVerifier(),
		Monitor:  handoffParam(q, "monitor"),
		Target:   handoffParam(q, "target"),
		Plan:     handoffParam(q, "plan"),
	}
	if q.Get("from") == "sign-up" {
		st.From = "sign-up"
	}
	signed, err := h.signState(st, time.Now())
	if err != nil {
		respond.Error(w, http.StatusInternalServerError, "internal error", "internal_error")
		return
	}
	h.setStateCookie(w, signed, int(oauthStateTTL.Seconds()))
	// The provider's fixed authorization endpoint from code; nothing in the request picks the host.
	http.Redirect(w, r, p.conf.AuthCodeURL(state, oauth2.S256ChallengeOption(st.Verifier)), http.StatusFound) // nosemgrep: go.lang.security.injection.open-redirect.open-redirect
}

// OAuthCallback GET /api/v1/auth/oauth/{provider}/callback checks the state,
// reads the person from the provider, finds or creates their account, signs
// them in and sends them on to the app's /auth/complete.
func (h *AuthHandler) OAuthCallback(w http.ResponseWriter, r *http.Request) {
	name := chi.URLParam(r, "provider")
	p, ok := h.oauth[name]
	if !ok {
		respond.Error(w, http.StatusNotFound, "unknown sign-in provider", "not_found")
		return
	}
	h.setStateCookie(w, "", -1)

	st, err := h.checkCallbackState(r, p)
	if err != nil {
		slog.Info("oauth callback refused", "provider", name, "err", err)
		h.oauthFail(w, r, p, oauthErrFailed)
		return
	}
	pu, err := h.exchangeAndFetch(r, p, st)
	if err != nil {
		slog.Warn("oauth exchange failed", "provider", name, "err", err)
		h.oauthFail(w, r, p, oauthErrFailed)
		return
	}
	user, created, code := h.resolveProviderUser(r.Context(), p, pu)
	if code != "" {
		h.oauthFail(w, r, p, code)
		return
	}
	if err := h.issueTokens(w, r, user); err != nil {
		h.oauthFail(w, r, p, oauthErrFailed)
		return
	}
	http.Redirect(w, r, h.completeURL(st, name, created), http.StatusFound)
}

func (h *AuthHandler) checkCallbackState(r *http.Request, p *oauthProvider) (oauthState, error) {
	q := r.URL.Query()
	if e := q.Get("error"); e != "" {
		return oauthState{}, fmt.Errorf("provider error %q", e)
	}
	c, err := r.Cookie(oauthStateCookie)
	if err != nil {
		return oauthState{}, errors.New("no state cookie")
	}
	st, err := h.parseState(c.Value)
	if err != nil {
		return oauthState{}, err
	}
	if st.Provider != p.name || st.State == "" || q.Get("state") != st.State {
		return oauthState{}, errors.New("state mismatch")
	}
	return st, nil
}

func (h *AuthHandler) exchangeAndFetch(r *http.Request, p *oauthProvider, st oauthState) (providerUser, error) {
	ctx, cancel := context.WithTimeout(r.Context(), 15*time.Second)
	defer cancel()
	tok, err := p.conf.Exchange(ctx, r.URL.Query().Get("code"), oauth2.VerifierOption(st.Verifier))
	if err != nil {
		return providerUser{}, err
	}
	return p.fetchUser(ctx, p.conf.Client(ctx, tok))
}

// resolveProviderUser finds the account for a provider's person, linking or
// creating one as PRD accounts lays out. A non-empty code is the error to show.
func (h *AuthHandler) resolveProviderUser(ctx context.Context, p *oauthProvider, pu providerUser) (db.User, bool, string) {
	user, err := h.queries.GetUserByIdentity(ctx, db.GetUserByIdentityParams{Provider: p.name, ProviderUserID: pu.ID})
	if err == nil {
		return user, false, ""
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return db.User{}, false, oauthErrFailed
	}
	email := strings.ToLower(strings.TrimSpace(pu.Email))
	if !pu.EmailVerified || email == "" {
		return db.User{}, false, oauthErrNoVerifiedEmail
	}
	existing, err := h.queries.GetUserByEmail(ctx, email)
	switch {
	case err == nil:
		user, code := h.linkProvider(ctx, p, pu, existing)
		return user, false, code
	case errors.Is(err, pgx.ErrNoRows):
		user, err := h.createProviderAccount(ctx, p, pu, email)
		if err != nil {
			slog.Warn("oauth sign-up failed", "provider", p.name, "err", err)
			return db.User{}, false, oauthErrFailed
		}
		return user, true, ""
	default:
		return db.User{}, false, oauthErrFailed
	}
}

// linkProvider links a provider to the account its verified email names. A
// password on that account goes, with every session (ADR auth): a password
// sign-up never proved the email, so whoever set it may not own it.
func (h *AuthHandler) linkProvider(ctx context.Context, p *oauthProvider, pu providerUser, user db.User) (db.User, string) {
	if _, err := h.queries.GetUserIdentityByProvider(ctx, db.GetUserIdentityByProviderParams{UserID: user.ID, Provider: p.name}); err == nil {
		return db.User{}, oauthErrConflict
	} else if !errors.Is(err, pgx.ErrNoRows) {
		return db.User{}, oauthErrFailed
	}
	hadPassword := user.PasswordHash != ""
	err := pgx.BeginFunc(ctx, h.db, func(tx pgx.Tx) error {
		qtx := h.queries.WithTx(tx)
		if err := qtx.CreateUserIdentity(ctx, db.CreateUserIdentityParams{UserID: user.ID, Provider: p.name, ProviderUserID: pu.ID}); err != nil {
			return err
		}
		if !hadPassword {
			return nil
		}
		if err := qtx.ClearUserPassword(ctx, user.ID); err != nil {
			return err
		}
		return qtx.DeleteUserRefreshTokens(ctx, user.ID)
	})
	if err != nil {
		slog.Warn("oauth link failed", "provider", p.name, "err", err)
		return db.User{}, oauthErrFailed
	}
	user.PasswordHash = ""
	go func(to string) {
		if err := h.mailer.SendProviderLinked(to, p.label, h.cfg.AppURL, hadPassword); err != nil {
			slog.Warn("provider linked email failed", "err", err)
		}
	}(user.Email)
	return user, ""
}

// createProviderAccount makes the org and a user with no password and no
// accepted terms, which the app's terms page asks for next.
func (h *AuthHandler) createProviderAccount(ctx context.Context, p *oauthProvider, pu providerUser, email string) (db.User, error) {
	var user db.User
	err := pgx.BeginFunc(ctx, h.db, func(tx pgx.Tx) error {
		qtx := h.queries.WithTx(tx)
		org, err := qtx.CreateOrg(ctx, strings.SplitN(email, "@", 2)[0])
		if err != nil {
			return err
		}
		user, err = qtx.CreateProviderUser(ctx, db.CreateProviderUserParams{OrgID: org.ID, Email: email})
		if err != nil {
			return err
		}
		return qtx.CreateUserIdentity(ctx, db.CreateUserIdentityParams{UserID: user.ID, Provider: p.name, ProviderUserID: pu.ID})
	})
	if err != nil {
		return db.User{}, err
	}
	go func(to string) {
		if err := h.mailer.SendWelcome(to, h.cfg.AppURL); err != nil {
			slog.Warn("welcome email failed", "err", err)
		}
	}(user.Email)
	return user, nil
}

// completeURL is the app page that carries on as the sign-up form would:
// past the terms page for a new account, then to the hand-off's monitor or
// plan, or the dashboard.
func (h *AuthHandler) completeURL(st oauthState, provider string, created bool) string {
	q := url.Values{}
	for k, v := range map[string]string{"monitor": st.Monitor, "target": st.Target, "plan": st.Plan} {
		if v != "" {
			q.Set(k, v)
		}
	}
	// via: which provider signed the visitor in, so the sign-in page can mark
	// it last used; new: an account was made, for the sign_up event.
	q.Set("via", provider)
	if created {
		q.Set("new", provider)
	}
	u := strings.TrimRight(h.cfg.AppURL, "/") + "/auth/complete"
	if len(q) > 0 {
		u += "?" + q.Encode()
	}
	return u
}

// oauthFail sends a refused or failed provider sign-in back to the app with
// the reason (PRD accounts).
func (h *AuthHandler) oauthFail(w http.ResponseWriter, r *http.Request, p *oauthProvider, code string) {
	q := url.Values{"oauth_error": {code}, "provider": {p.name}}
	page := "/sign-in"
	// The visitor's own signed state, when it is still there, says which page
	// they started on and carries their hand-off back to it, whatever failed.
	if c, err := r.Cookie(oauthStateCookie); err == nil {
		if st, err := h.parseState(c.Value); err == nil && st.Provider == p.name {
			for k, v := range map[string]string{"monitor": st.Monitor, "target": st.Target, "plan": st.Plan} {
				if v != "" {
					q.Set(k, v)
				}
			}
			if st.From == "sign-up" {
				page = "/sign-up"
			}
		}
	}
	http.Redirect(w, r, strings.TrimRight(h.cfg.AppURL, "/")+page+"?"+q.Encode(), http.StatusFound)
}
