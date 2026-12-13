package server

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	"github.com/go-chi/httprate"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/checkmeup/checkmeup/internal/config"
	"github.com/checkmeup/checkmeup/internal/db"
	"github.com/checkmeup/checkmeup/internal/email"
	"github.com/checkmeup/checkmeup/internal/handler"
	apimiddleware "github.com/checkmeup/checkmeup/internal/middleware"
	"github.com/checkmeup/checkmeup/internal/rdap"
	"github.com/checkmeup/checkmeup/internal/respond"
	"github.com/checkmeup/checkmeup/internal/slack"
	"github.com/checkmeup/checkmeup/internal/telegram"
	"github.com/checkmeup/checkmeup/internal/twilio"
	"github.com/checkmeup/checkmeup/internal/webhook"
	"github.com/checkmeup/checkmeup/internal/whois"
	"github.com/checkmeup/checkmeup/internal/worker"
)

type Server struct {
	cfg     *config.Config
	logger  *slog.Logger
	db      *pgxpool.Pool
	router  *chi.Mux
	version string
	spa     spaRoutes
}

func New(cfg *config.Config, logger *slog.Logger, db *pgxpool.Pool, version string) *Server {
	s := &Server{cfg: cfg, logger: logger, db: db, version: version}
	s.router = s.buildRouter()
	return s
}

func (s *Server) buildRouter() *chi.Mux {
	r := chi.NewRouter()

	// kamal-proxy (config/deploy.yml) terminates TLS and forwards traffic
	// for both checkmeup.net and www.checkmeup.net so the www variant isn't
	// a dead 404/cert-error dead end. Kamal can't set kamal-proxy's
	// canonical host, so its own HTTPS redirect is off (ssl_redirect: false)
	// and this sends plain HTTP and www to the one canonical URL every
	// OG/canonical/sitemap URL already assumes, in one hop, first thing,
	// before any other middleware does real work.
	r.Use(s.redirectCanonical())
	// Populates the context clientIPKey reads from: the TCP peer, replaced
	// by the visitor's address when the peer is kamal-proxy.
	r.Use(middleware.ClientIPFromRemoteAddr)
	r.Use(clientIPFromProxy)
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   s.cfg.CORSOrigins,
		AllowedMethods:   []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Content-Type"},
		AllowCredentials: true,
		MaxAge:           300,
	}))
	r.Use(s.securityHeaders())
	// Answers HEAD on any GET route instead of a 405: link checkers, SEO
	// crawlers and uptime monitors send HEAD and read a 405 as a broken page.
	r.Use(middleware.GetHead)
	r.Use(middleware.RequestID)
	r.Use(middleware.Recoverer)
	r.Use(s.requestLogger())
	r.Use(middleware.Compress(5,
		"text/html", "text/css", "text/javascript", "application/javascript",
		"application/json", "image/svg+xml",
	))
	r.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// A body over the cap is refused before any handler runs. One that
			// doesn't declare its size (chunked) is read up to the cap first,
			// so it gets the same 413 instead of a handler's 400.
			if r.ContentLength < 0 {
				body, err := io.ReadAll(io.LimitReader(r.Body, maxBodyBytes+1))
				if err != nil {
					respond.Error(w, http.StatusBadRequest, "invalid request body", "bad_request")
					return
				}
				r.Body = io.NopCloser(bytes.NewReader(body))
				r.ContentLength = int64(len(body))
			}
			if r.ContentLength > maxBodyBytes {
				respond.Error(w, http.StatusRequestEntityTooLarge, "request body too large", "body_too_large")
				return
			}
			r.Body = http.MaxBytesReader(w, r.Body, maxBodyBytes)
			next.ServeHTTP(w, r)
		})
	})

	tg := telegram.NewClient(s.cfg.TelegramBotToken)
	mailer := email.NewSender(s.cfg.ResendAPIKey)
	wh := webhook.NewClient()
	sl := slack.NewClient()
	sm := twilio.NewClient(s.cfg.TwilioAccountSID, s.cfg.TwilioAPIKeySID, s.cfg.TwilioAPIKeySecret, s.cfg.TwilioMessagingServiceSID,
		twilio.StatusCallbackURL(s.cfg.BaseURL, s.cfg.JWTSecret))
	auth := handler.NewAuthHandler(s.cfg, s.db)
	monitors := handler.NewMonitorHandler(s.cfg, s.db, tg)
	settings := handler.NewSettingsHandler(s.cfg, tg)
	notifChannels := handler.NewNotificationChannelHandler(s.db, tg, mailer, wh, sl, sm)
	ping := handler.NewPingHandler(s.db, tg, mailer, wh, sl, sm)
	smsStatus := handler.NewSMSStatusHandler(s.db, mailer, twilio.StatusCallbackToken(s.cfg.JWTSecret))
	statusPages := handler.NewStatusPageHandler(s.db)
	statusPublic := handler.NewStatusPublicHandler(s.db)
	billing := handler.NewBillingHandler(s.cfg, s.db)
	maintenance := handler.NewMaintenanceHandler(s.db)
	projects := handler.NewProjectHandler(s.db)
	incidents := handler.NewIncidentHandler(s.db)
	suggestions := handler.NewSuggestionHandler(s.cfg, s.db)
	apiKeys := handler.NewAPIKeyHandler(s.db)
	stats := handler.NewStatsHandler(s.db)
	tools := handler.NewToolsHandler(rdap.NewClient(), whois.NewClient())
	mcpServer := handler.NewMCPHandler(s.cfg, s.db, s.version)

	// Public status page — registered before SPA catch-all so Go handles it
	r.With(httprate.LimitBy(300, time.Minute, clientIPKey)).Get("/status/{slug}", statusPublic.ServeHTTP)

	// Badges (PRD status-badges): embeddable SVGs, rate-limited per ADR limits (not exempted
	// just because they're images — README/CDN embeds can hit these often,
	// so the limit is generous relative to auth routes; Cache-Control on the
	// response is the primary defense against repeat hits).
	r.With(httprate.LimitBy(300, time.Minute, clientIPKey)).Get("/status/{slug}/badge.svg", statusPublic.ServePageBadge)
	r.With(httprate.LimitBy(300, time.Minute, clientIPKey)).Get("/status/{slug}/badge/{monitor_id}.svg", statusPublic.ServeMonitorBadge)

	// A page's overall status and combined 90-day strip as JSON, for embedding
	// a live strip elsewhere (the landing page shows checkmeup.net's own).
	r.With(httprate.LimitBy(300, time.Minute, clientIPKey)).Get("/status/{slug}/summary.json", statusPublic.ServeSummary)

	if s.cfg.StaticDir != "" {
		r.Get("/*", s.handleSPA)
	}
	// kamal-proxy's health check (its default path, config/deploy.yml sets
	// none): a new container takes traffic only once this answers 200. It
	// must be a real route — the SPA fallback answers a path with no web-app
	// route with a 404 (ADR seo).
	r.Get("/up", s.handleHealth)

	// No-auth public endpoints
	r.With(httprate.LimitBy(60, time.Minute, pingTokenKey)).Get("/ping/{token}", ping.ReceivePing)
	r.With(httprate.LimitBy(60, time.Minute, pingTokenKey)).Get("/ping/{token}/start", ping.ReceivePingStart)
	r.With(httprate.LimitBy(60, time.Minute, clientIPKey)).Post("/webhook/telegram", settings.HandleTelegramWebhook)
	r.With(httprate.LimitBy(60, time.Minute, clientIPKey)).Post("/webhook/paddle", billing.Webhook)
	// Twilio posts several status callbacks per SMS, all from its own IPs.
	r.With(httprate.LimitBy(300, time.Minute, clientIPKey)).Post(twilio.StatusCallbackPath+"/{token}", smsStatus.HandleStatus)

	r.Route("/api/v1", func(r chi.Router) {
		r.Get("/health", s.handleHealth)

		// Platform-wide totals for the landing page, no auth: counts only,
		// cached an hour in the handler.
		r.With(httprate.LimitBy(60, time.Minute, clientIPKey)).Get("/stats", stats.ServeStats)

		// A step of the sign-up funnel the app counts for every visitor, cookie
		// banner or not (ADR frontend, apps/web/src/lib/funnel.ts). The count is
		// kamal-proxy's log line for the request, so the API keeps nothing.
		r.With(httprate.LimitBy(60, time.Minute, clientIPKey)).Post("/hit", handleHit)

		// Free SSL, domain expiry and DNS checkers (PRD free-tools), no auth:
		// each request is a live check against a host the visitor names. The
		// domain one also has a ceiling across all visitors, since its WHOIS
		// queries go to the same registry servers paying monitors depend on,
		// and a registry that bans our IP breaks them (ADR domain-lookups).
		r.With(httprate.LimitBy(5, time.Minute, clientIPKey)).Get("/tools/ssl", tools.CheckSSL)
		r.With(httprate.LimitBy(5, time.Minute, clientIPKey)).Get("/tools/dns", tools.CheckDNS)
		r.With(
			httprate.LimitBy(5, time.Minute, clientIPKey),
			httprate.LimitBy(30, time.Minute, httprate.Key("*")),
		).Get("/tools/domain", tools.CheckDomain)
		// The cron explainer only parses: no outside call, and the page asks as
		// the visitor types, so its limit is higher than the checkers'.
		r.With(httprate.LimitBy(60, time.Minute, clientIPKey)).Get("/tools/cron", tools.ExplainCron)

		r.Route("/auth", func(r chi.Router) {
			r.With(httprate.LimitBy(5, time.Hour, clientIPKey)).Post("/sign-up", auth.SignUp)
			r.With(httprate.LimitBy(10, 10*time.Minute, clientIPKey)).Post("/sign-in", auth.SignIn)
			r.With(httprate.LimitBy(30, time.Minute, clientIPKey)).Post("/sign-out", auth.SignOut)
			r.With(httprate.LimitBy(30, time.Minute, clientIPKey)).Post("/refresh", auth.Refresh)
			r.With(httprate.LimitBy(3, 10*time.Minute, clientIPKey)).Post("/forgot-password", auth.ForgotPassword)
			r.With(httprate.LimitBy(10, time.Hour, clientIPKey)).Post("/reset-password", auth.ResetPassword)
			// Google and GitHub sign-in (PRD accounts): limits of their own,
			// beside the password sign-in's.
			r.With(httprate.LimitBy(30, time.Minute, clientIPKey)).Get("/providers", auth.OAuthProviders)
			r.With(httprate.LimitBy(10, 10*time.Minute, clientIPKey)).Get("/oauth/{provider}/start", auth.OAuthStart)
			r.With(httprate.LimitBy(10, 10*time.Minute, clientIPKey)).Get("/oauth/{provider}/callback", auth.OAuthCallback)
		})

		r.Group(func(r chi.Router) {
			r.Use(apimiddleware.RequireAuth(s.cfg.JWTSecret))
			// Blanket per-org ceiling on every authenticated route, on top
			// of any tighter per-route limit below — bounds how hard a
			// leaked/compromised access token can hammer the API even
			// though it already passed auth. Keyed by org (not IP) since
			// the whole point is limiting a token, not an address.
			r.Use(httprate.LimitBy(300, time.Minute, authOrgKey))

			r.Get("/me", auth.Me)
			r.Post("/auth/accept-terms", auth.AcceptTerms)
			r.With(
				httprate.LimitBy(5, time.Hour, clientIPKey, httprate.WithLimitHandler(suggestionRateLimited)),
				httprate.LimitBy(20, time.Hour, authOrgKey, httprate.WithLimitHandler(suggestionRateLimited)),
			).Post("/suggestions", suggestions.SubmitSuggestion)

			r.Route("/api-keys", func(r chi.Router) {
				r.Get("/", apiKeys.ListAPIKeys)
				r.Post("/", apiKeys.CreateAPIKey)
				r.Delete("/{id}", apiKeys.RevokeAPIKey)
			})

			r.Route("/notification-channels", func(r chi.Router) {
				r.Get("/", notifChannels.ListNotificationChannels)
				r.Post("/", notifChannels.CreateNotificationChannel)
				r.With(httprate.LimitBy(5, time.Minute, clientIPKey)).Post("/test", notifChannels.TestNotificationChannel)
				r.Route("/{id}", func(r chi.Router) {
					r.Patch("/", notifChannels.UpdateNotificationChannel)
					r.Delete("/", notifChannels.DeleteNotificationChannel)
					r.Post("/regenerate-secret", notifChannels.RegenerateWebhookSecret)
				})
			})

			// Hourly check results for every monitor, feeding the check strips
			// on the dashboard and the /monitors list.
			r.Get("/monitors/check-history", monitors.ListCheckHistory)

			r.Route("/monitors/cron", func(r chi.Router) {
				r.Get("/", monitors.ListCronMonitors)
				r.Post("/", monitors.CreateCronMonitor)
				r.Route("/{id}", func(r chi.Router) {
					r.Get("/", monitors.GetCronMonitor)
					r.Patch("/", monitors.UpdateCronMonitor)
					r.Delete("/", monitors.DeleteCronMonitor)
					r.Post("/pause", monitors.PauseCronMonitor)
					r.Post("/resume", monitors.ResumeCronMonitor)
					r.Get("/pings", monitors.GetCronPings)
				})
			})

			r.Route("/monitors/uptime", func(r chi.Router) {
				r.Get("/", monitors.ListUptimeMonitors)
				r.Post("/", monitors.CreateUptimeMonitor)
				r.Route("/{id}", func(r chi.Router) {
					r.Get("/", monitors.GetUptimeMonitor)
					r.Patch("/", monitors.UpdateUptimeMonitor)
					r.Delete("/", monitors.DeleteUptimeMonitor)
					r.Post("/pause", monitors.PauseUptimeMonitor)
					r.Post("/resume", monitors.ResumeUptimeMonitor)
				})
			})

			r.Route("/billing", func(r chi.Router) {
				r.Get("/", billing.GetBillingInfo)
				// Real Paddle API calls, not just DB writes — tighter than
				// the blanket per-org limit above since a normal org
				// changes plans a handful of times a year, not per minute.
				r.With(httprate.LimitBy(20, time.Hour, authOrgKey)).Post("/checkout", billing.CreateCheckout)
				r.With(httprate.LimitBy(20, time.Hour, authOrgKey)).Post("/change-plan", billing.ChangePlan)
			})

			r.Route("/status-pages", func(r chi.Router) {
				r.Get("/check-slug", statusPages.CheckSlug)
				r.Get("/", statusPages.ListStatusPages)
				r.Post("/", statusPages.CreateStatusPage)
				r.Route("/{id}", func(r chi.Router) {
					r.Get("/", statusPages.GetStatusPage)
					r.Patch("/", statusPages.UpdateStatusPage)
					r.Delete("/", statusPages.DeleteStatusPage)
					r.Put("/monitors", statusPages.SetStatusPageMonitors)
				})
			})

			r.Route("/monitors/ssl", func(r chi.Router) {
				r.Get("/", monitors.ListSSLMonitors)
				r.Post("/", monitors.CreateSSLMonitor)
				r.Route("/{id}", func(r chi.Router) {
					r.Get("/", monitors.GetSSLMonitor)
					r.Patch("/", monitors.UpdateSSLMonitor)
					r.Delete("/", monitors.DeleteSSLMonitor)
					r.Post("/pause", monitors.PauseSSLMonitor)
					r.Post("/resume", monitors.ResumeSSLMonitor)
				})
			})

			r.Route("/monitors/domain", func(r chi.Router) {
				r.Get("/", monitors.ListDomainMonitors)
				r.Post("/", monitors.CreateDomainMonitor)
				r.Route("/{id}", func(r chi.Router) {
					r.Get("/", monitors.GetDomainMonitor)
					r.Patch("/", monitors.UpdateDomainMonitor)
					r.Delete("/", monitors.DeleteDomainMonitor)
					r.Post("/pause", monitors.PauseDomainMonitor)
					r.Post("/resume", monitors.ResumeDomainMonitor)
				})
			})

			r.Route("/monitors/port", func(r chi.Router) {
				r.Get("/", monitors.ListPortMonitors)
				r.Post("/", monitors.CreatePortMonitor)
				r.Route("/{id}", func(r chi.Router) {
					r.Get("/", monitors.GetPortMonitor)
					r.Patch("/", monitors.UpdatePortMonitor)
					r.Delete("/", monitors.DeletePortMonitor)
					r.Post("/pause", monitors.PausePortMonitor)
					r.Post("/resume", monitors.ResumePortMonitor)
				})
			})

			r.Route("/monitors/dns", func(r chi.Router) {
				r.Get("/", monitors.ListDNSMonitors)
				r.Post("/", monitors.CreateDNSMonitor)
				r.Route("/{id}", func(r chi.Router) {
					r.Get("/", monitors.GetDNSMonitor)
					r.Patch("/", monitors.UpdateDNSMonitor)
					r.Delete("/", monitors.DeleteDNSMonitor)
					r.Post("/pause", monitors.PauseDNSMonitor)
					r.Post("/resume", monitors.ResumeDNSMonitor)
				})
			})

			r.Route("/maintenance-windows", func(r chi.Router) {
				r.Get("/", maintenance.ListMaintenanceWindows)
				r.Post("/", maintenance.CreateMaintenanceWindow)
				r.Route("/{id}", func(r chi.Router) {
					r.Get("/", maintenance.GetMaintenanceWindow)
					r.Patch("/", maintenance.UpdateMaintenanceWindow)
					r.Delete("/", maintenance.DeleteMaintenanceWindow)
					r.Post("/end", maintenance.EndMaintenanceWindowNow)
				})
			})

			r.Route("/projects", func(r chi.Router) {
				r.Get("/", projects.ListProjects)
				r.Post("/", projects.CreateProject)
				r.Route("/{id}", func(r chi.Router) {
					r.Patch("/", projects.RenameProject)
					r.Delete("/", projects.DeleteProject)
					r.Put("/monitors", projects.SetProjectMonitors)
				})
			})

			r.Route("/incidents", func(r chi.Router) {
				r.Get("/", incidents.ListIncidents)
				r.Post("/", incidents.CreateIncident)
				r.Route("/{id}", func(r chi.Router) {
					r.Get("/", incidents.GetIncident)
					r.Patch("/", incidents.UpdateIncidentTitle)
					r.Delete("/", incidents.DeleteIncident)
					r.Post("/updates", incidents.PostIncidentUpdate)
					r.Patch("/updates/{updateId}", incidents.UpdateIncidentUpdateMessage)
				})
			})
		})

		// Public API (PRD public-api / ADR auth): authenticated via X-API-Key, never
		// the session cookie — deliberately its own route group rather than
		// nested under the RequireAuth group above, so the two auth
		// mechanisms can never be silently conflated.
		r.Route("/public", func(r chi.Router) {
			r.Use(apimiddleware.RequireAPIKey(db.New(s.db)))
			r.Use(httprate.LimitBy(60, time.Minute, apiKeyRateKey))

			r.Get("/monitors/cron/{id}/status", monitors.GetCronStatus)
			r.Get("/monitors/uptime/{id}/status", monitors.GetUptimeStatus)
			r.Get("/monitors/ssl/{id}/status", monitors.GetSSLStatus)
			r.Get("/monitors/domain/{id}/status", monitors.GetDomainStatus)
			r.Get("/monitors/port/{id}/status", monitors.GetPortStatus)
			r.Get("/monitors/dns/{id}/status", monitors.GetDNSStatus)
		})

		// The MCP server (PRD mcp-server): the same X-API-Key auth as the public
		// API and its own limit per key (ADR limits). Every MCP message is a
		// POST, so a key's scope is checked per tool, not here (ADR auth).
		r.With(
			apimiddleware.RequireAPIKey(db.New(s.db)),
			httprate.LimitBy(60, time.Minute, apiKeyRateKey, httprate.WithLimitHandler(apiKeyRateLimited)),
		).Handle("/mcp", mcpServer)
	})

	return r
}

// shutdownTimeout bounds how long Run waits for requests in flight once it is
// told to stop.
const shutdownTimeout = 10 * time.Second

// Run serves until ctx is cancelled, then stops accepting connections and
// waits up to shutdownTimeout for the requests in flight to finish, so a
// deploy doesn't cut a ping or an API call off halfway.
func (s *Server) Run(ctx context.Context) error {
	addr := fmt.Sprintf(":%s", s.cfg.Port)
	s.logger.Info("server starting", "addr", addr, "env", s.cfg.Env)
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return fmt.Errorf("listen on %s: %w", addr, err)
	}
	return s.serve(ctx, ln)
}

// serve is Run on a listener already open, so a test can hand it one it holds
// instead of a port it closed and hopes is still free.
func (s *Server) serve(ctx context.Context, ln net.Listener) error {
	srv := &http.Server{
		Handler:      s.router,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	served := make(chan error, 1)
	go func() { served <- srv.Serve(ln) }()
	select {
	case err := <-served:
		return err
	case <-ctx.Done():
	}
	shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()
	return srv.Shutdown(shutdownCtx)
}

// clientIPKey keys a rate limit by the visitor's IP, as clientIPFromProxy
// resolved it (IPv6 by /64).
func clientIPKey(r *http.Request) (string, error) {
	return httprate.CanonicalizeIP(middleware.GetClientIP(r.Context())), nil
}

// clientIPFromProxy replaces the TCP peer with the rightmost X-Forwarded-For
// entry when the peer is a private or loopback address. In production that
// peer is kamal-proxy (config/deploy.yml), which always appends the address
// it accepted the connection from, so the rightmost entry is the visitor's
// and can't be forged; without this, every visitor shares kamal-proxy's
// address and one rate-limit bucket. A peer on a public address connected
// directly, so whatever X-Forwarded-For it sends is ignored.
func clientIPFromProxy(next http.Handler) http.Handler {
	fromXFF := middleware.ClientIPFromXFF()(next)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		peer := middleware.GetClientIPAddr(r.Context())
		if peer.IsPrivate() || peer.IsLoopback() {
			fromXFF.ServeHTTP(w, r)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// pingTokenKey rate-limits cron pings per token rather than per IP — a
// legitimate monitored job always pings from the same token regardless of
// which IP it runs from, and keying by IP would let a single noisy or
// NAT-shared IP throttle every token behind it.
func pingTokenKey(r *http.Request) (string, error) {
	return chi.URLParam(r, "token"), nil
}

// authOrgKey rate-limits per org rather than per IP, so a single abusive
// org can't dodge an IP-keyed limit by rotating addresses. Only usable
// behind RequireAuth, since it reads claims out of the request context.
func authOrgKey(r *http.Request) (string, error) {
	claims := apimiddleware.ClaimsFrom(r.Context())
	if claims == nil {
		return "", errors.New("no claims in context")
	}
	return claims.OrgID, nil
}

// apiKeyRateKey rate-limits the public API per API key rather than per org
// or IP — bounds how hard a single leaked/misbehaving key can hammer the
// API regardless of how many keys an org has or what network it calls from.
func apiKeyRateKey(r *http.Request) (string, error) {
	key := r.Header.Get("X-API-Key")
	if key == "" {
		return "", errors.New("no API key in request")
	}
	return key, nil
}

// apiKeyRateLimited answers a key over its limit in ADR api's error format;
// httprate has set Retry-After by the time it runs.
func apiKeyRateLimited(w http.ResponseWriter, _ *http.Request) {
	respond.Error(w, http.StatusTooManyRequests, "too many requests on this API key — try again later", "rate_limited")
}

func suggestionRateLimited(w http.ResponseWriter, r *http.Request) {
	respond.Error(w, http.StatusTooManyRequests, "Too many suggestions submitted — try again later.", "rate_limited")
}

func (s *Server) handleSPA(w http.ResponseWriter, r *http.Request) {
	// One URL form per page: /blog/x/ 301s to /blog/x (query kept) — the
	// form the sitemap, prerendered files, and every canonical tag use.
	// Serving both with 200 made each trailing-slash variant a duplicate page
	// in search indexes. The target is "/" plus the path with every leading
	// and trailing "/" or "\" trimmed, so it is always a path on this host:
	// "//evil.example/" and "/\evil.example/" (browsers read "/\" as "//")
	// can't become a protocol-relative redirect to another site.
	if p := r.URL.Path; len(p) > 1 && strings.HasSuffix(p, "/") {
		target := "/" + strings.Trim(p, "/\\")
		if r.URL.RawQuery != "" {
			target += "?" + r.URL.RawQuery
		}
		http.Redirect(w, r, target, http.StatusMovedPermanently) // nosemgrep: go.lang.security.injection.open-redirect.open-redirect -- same-host path only, see above
		return
	}

	name := filepath.Join(s.cfg.StaticDir, filepath.Clean("/"+r.URL.Path))
	info, err := os.Stat(name)
	if os.IsNotExist(err) {
		// index.html is unhashed and must be revalidated every time, or
		// deploys wouldn't reach clients holding a cached copy.
		w.Header().Set("Cache-Control", "no-cache")
		if page := s.spa.notFoundPage(s.cfg.StaticDir, r.URL.Path); page != nil {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write(page)
			return
		}
		http.ServeFile(w, r, filepath.Join(s.cfg.StaticDir, "index.html"))
		return
	}
	if err == nil && info.IsDir() {
		// Prerendered routes (ADR seo) are directories containing their own
		// index.html (e.g. /pricing -> dist/pricing/index.html). Serve that
		// file directly rather than passing the bare directory to
		// http.ServeFile below, which would 301-redirect to a trailing-slash
		// URL — an extra hop on every marketing/blog URL in the sitemap.
		name = filepath.Join(name, "index.html")
	}
	if strings.HasPrefix(r.URL.Path, "/assets/") {
		// Vite content-hashes every file under /assets/ (new hash per
		// build), so a cached copy can never go stale under its old name.
		w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
	} else {
		// Unhashed public/ files (favicon.svg, theme-init.js) — same
		// revalidate-every-time reasoning as index.html above.
		w.Header().Set("Cache-Control", "no-cache")
	}
	http.ServeFile(w, r, name)
}

// handleHit answers a funnel count with no content: the request itself,
// logged by kamal-proxy with its query and Referer, is the count
// (scripts/proxy-traffic.py).
func handleHit(w http.ResponseWriter, _ *http.Request) {
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()

	if err := s.db.Ping(ctx); err != nil {
		s.logger.Error("health check: db ping failed", "err", err)
		respond.Error(w, http.StatusServiceUnavailable, "database unavailable", "db_unavailable")
		return
	}
	// A stalled worker checks and alerts nothing while the API still answers,
	// so the external uptime service watching this sees it (PRD alert-delivery).
	if worker.Stalled() {
		s.logger.Error("health check: worker stalled")
		respond.Error(w, http.StatusServiceUnavailable, "worker stalled", "worker_stalled")
		return
	}

	respond.JSON(w, http.StatusOK, map[string]string{"status": "ok", "version": s.version})
}

// contentSecurityPolicy allow-lists the third parties actually loaded by the
// SPA: Google Tag Manager/Analytics (ADR frontend) and Paddle's checkout overlay
// (ADR billing). Paddle's own JS dynamically pulls in more of *.paddle.com than
// its cdn.paddle.com entry point, so those directives are host-wildcarded
// per Paddle's own CSP guidance rather than enumerated.
//
// img-src is wide open (any https origin) rather than allow-listed: status
// pages render an org-supplied LogoURL (see StatusPageCreateView.vue) that
// can point at any external host, so a tight img-src would silently break
// every custom-logo status page instead of failing loudly.
// maxBodyBytes caps every request body: no legitimate payload exceeds 64 KB.
const maxBodyBytes = 64 * 1024

const contentSecurityPolicy = "default-src 'self'; " +
	"script-src 'self' https://www.googletagmanager.com https://cdn.paddle.com; " +
	"style-src 'self' 'unsafe-inline' https://fonts.googleapis.com; " +
	"img-src 'self' data: https:; " +
	"connect-src 'self' https://www.googletagmanager.com https://www.google-analytics.com https://*.google-analytics.com https://*.analytics.google.com https://*.paddle.com; " +
	"frame-src https://*.paddle.com; " +
	"font-src 'self' https://fonts.gstatic.com; " +
	"object-src 'none'; " +
	"base-uri 'self'; " +
	"form-action 'self'; " +
	"frame-ancestors 'none'"

// securityHeaders sets response headers with no legitimate reason to be
// absent — they cost nothing per-request and the app has no product need
// (embeds, third-party framing) that would justify leaving them off.
func (s *Server) securityHeaders() func(http.Handler) http.Handler {
	secure := !s.cfg.IsDev()
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			h := w.Header()
			h.Set("X-Content-Type-Options", "nosniff")
			h.Set("X-Frame-Options", "DENY")
			h.Set("Referrer-Policy", "strict-origin-when-cross-origin")
			h.Set("Content-Security-Policy", contentSecurityPolicy)
			if secure {
				// Only sent over HTTPS (prod) — sending it over plain HTTP
				// dev has no effect but is a confusing thing to see in
				// devtools while debugging.
				h.Set("Strict-Transport-Security", "max-age=31536000; includeSubDomains")
			}
			next.ServeHTTP(w, r)
		})
	}
}

// redirectCanonical 301s a request against www.<canonical-host> (derived
// from AppURL, e.g. www.checkmeup.net), or one that reached kamal-proxy over
// a scheme other than AppURL's, to the same path+query on the canonical
// scheme and host. kamal-proxy sets X-Forwarded-Proto from its own
// connection and drops the client's (forward_headers is off), so a client
// can't spoof it. A request without it (kamal-proxy's health check, local
// dev without a proxy) and any other Host are untouched.
func (s *Server) redirectCanonical() func(http.Handler) http.Handler {
	canonical, err := url.Parse(s.cfg.AppURL)
	wwwHost := ""
	if err == nil && canonical.Host != "" {
		wwwHost = "www." + canonical.Host
	}
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			proto := r.Header.Get("X-Forwarded-Proto")
			wrongScheme := proto != "" && proto != canonical.Scheme && r.Host == canonical.Host
			if wwwHost != "" && (r.Host == wwwHost || wrongScheme) {
				// Scheme+host always come from `canonical` (parsed once
				// from the AppURL config, never from the request) — only
				// path/query are copied from the incoming request, onto a
				// fresh copy so concurrent requests never share/mutate the
				// same *url.URL. An attacker controls where on this same
				// host they land, never what host they land on, so this
				// isn't an open redirect despite the request-derived path.
				target := *canonical
				target.Path = r.URL.Path
				target.RawQuery = r.URL.RawQuery
				http.Redirect(w, r, target.String(), http.StatusMovedPermanently) // nosemgrep: go.lang.security.injection.open-redirect.open-redirect -- target's Scheme/Host are always canonical's (config-derived), never r's; see comment above
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

func (s *Server) requestLogger() func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ww := middleware.NewWrapResponseWriter(w, r.ProtoMajor)
			start := time.Now()
			next.ServeHTTP(ww, r)
			s.logger.Info("request",
				"method", r.Method,
				"path", r.URL.Path,
				"status", ww.Status(),
				"duration", time.Since(start),
				"request_id", middleware.GetReqID(r.Context()),
			)
		})
	}
}
