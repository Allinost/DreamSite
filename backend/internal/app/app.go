package app

import (
	"context"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"dreamsite/backend/internal/admin"
	"dreamsite/backend/internal/ai"
	"dreamsite/backend/internal/auth"
	"dreamsite/backend/internal/chat"
	"dreamsite/backend/internal/config"
	"dreamsite/backend/internal/httpx"
	"dreamsite/backend/internal/identity"
	"dreamsite/backend/internal/layout"
	"dreamsite/backend/internal/notify"
	"dreamsite/backend/internal/platform"
	"dreamsite/backend/internal/quota"
	"dreamsite/backend/internal/ratelimit"
	"dreamsite/backend/internal/secrets"
	"dreamsite/backend/internal/settings"
	"dreamsite/backend/internal/site"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

func newServices(cfg config.Config, logger *slog.Logger) (*settings.Service, *identity.Service, *layout.Service, quota.HistoryStore, *notify.Service, *platform.Service, *auth.Service) {
	cipher, err := secrets.NewCipher(cfg.SecretKey)

	if err != nil {
		logger.Warn("DS_SECRET_KEY missing or invalid; using an ephemeral key (settings will not survive restart)",
			"error", err,
		)

		cipher, err = secrets.NewEphemeralCipher()

		if err != nil {
			logger.Error("cannot create credential cipher; management disabled", "error", err)
			return nil, nil, nil, quota.NewMemoryHistory(), nil, nil, nil
		}
	}

	var settingsStore settings.Store = settings.NewMemoryStore()
	var identityStore identity.Store = identity.NewMemoryStore()
	var layoutStore layout.Store = layout.NewMemoryStore()
	var historyStore quota.HistoryStore = quota.NewMemoryHistory()
	var notifyStore notify.Store = notify.NewMemoryStore()
	var authStore auth.Store = auth.NewMemoryStore()
	var platformStore platform.Store = platform.NewMemoryStore()

	if strings.TrimSpace(cfg.DatabaseURL) != "" {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		postgres, err := settings.NewPostgresStore(ctx, cfg.DatabaseURL)
		cancel()

		if err != nil {
			logger.Error("Postgres unavailable; using in-memory settings", "error", err)
		} else {
			settingsStore = postgres
			identityStore = identity.NewPostgresStore(postgres.Pool())
			layoutStore = layout.NewPostgresStore(postgres.Pool())
			historyStore = quota.NewPostgresHistory(postgres.Pool())
			notifyStore = notify.NewPostgresStore(postgres.Pool())
			authStore = auth.NewPostgresStore(postgres.Pool())
			platformStore = platform.NewPostgresStore(postgres.Pool())
			logger.Info("AI settings store ready", "store", "postgres")
		}
	} else {
		logger.Info("AI settings store ready", "store", "memory")
	}

	settingsService := settings.NewService(settingsStore, cipher)
	identityService := identity.NewService(identityStore)
	layoutService := layout.NewService(layoutStore)
	authService := auth.NewService(authStore)
	platformService := platform.NewService(platformStore, cipher, cfg.PublicBaseURL, cfg.WebBaseURL)
	notifyService := notify.NewServiceWithProvider(notifyStore, cipher, func(ctx context.Context) notify.SMTPConfig {
		config, err := platformService.SMTP(ctx)

		if err != nil {
			return notify.SMTPConfig{}
		}

		return notify.SMTPConfig{
			Host:     config.Host,
			Port:     config.Port,
			Username: config.Username,
			Password: config.Password,
			From:     config.From,
		}
	}, logger)

	if cfg.IsDevelopment() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		err := authService.SeedDemo(ctx)
		cancel()

		if err != nil {
			logger.Warn("seed demo account failed", "error", err)
		} else {
			logger.Info("demo account ready", "email", "demo@dreamsite.local")
		}
	}

	if strings.TrimSpace(cfg.AI.BaseURL) != "" {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		_, found, err := settingsService.Resolve(ctx, cfg.SiteSlug)

		if err == nil && !found {
			_, err = settingsService.Save(ctx, cfg.SiteSlug, settings.SaveInput{
				Provider: cfg.AI.Provider,
				BaseURL:  cfg.AI.BaseURL,
				Model:    cfg.AI.Model,
				APIKey:   cfg.AI.APIKey,
			})
		}
		cancel()

		if err != nil {
			logger.Warn("seed AI settings failed; management can configure it manually", "error", err)
		}
	}

	return settingsService, identityService, layoutService, historyStore, notifyService, platformService, authService
}

func New(cfg config.Config, logger *slog.Logger) http.Handler {
	router := chi.NewRouter()

	router.Use(middleware.RequestID)
	router.Use(middleware.RealIP)
	router.Use(middleware.Recoverer)
	router.Use(middleware.Timeout(120 * time.Second))
	router.Use(requestLogger(logger))
	router.Use(cors(cfg.AllowedOrigins))

	router.Get("/healthz", func(w http.ResponseWriter, r *http.Request) {
		httpx.JSON(w, http.StatusOK, map[string]any{
			"ok":      true,
			"service": "dreamsite-api",
			"env":     cfg.Env,
		})
	})

	settingsService, identityService, layoutService, historyStore, notifyService, platformService, authService := newServices(cfg, logger)
	startQuotaMaintenance(historyStore, logger)

	resolveProvider := func(ctx context.Context) (ai.ChatProvider, string, error) {
		if settingsService == nil {
			return nil, "", nil
		}

		resolved, found, err := settingsService.Resolve(ctx, cfg.SiteSlug)

		if err != nil || !found || strings.TrimSpace(resolved.BaseURL) == "" {
			return nil, "", err
		}

		provider, err := ai.NewChatProvider(ai.ChatProviderConfig{
			Kind:    ai.ProviderKind(resolved.Provider),
			BaseURL: resolved.BaseURL,
			APIKey:  resolved.APIKey,
			Model:   resolved.Model,
		})

		if err != nil {
			return nil, "", err
		}

		return provider, resolved.Model, nil
	}

	router.Route("/api/v1", func(r chi.Router) {
		r.Get("/site", site.Handler(cfg))
		r.Get("/site/config", site.ConfigHandler(cfg))
		r.Get("/site/identity", func(w http.ResponseWriter, request *http.Request) {
			if identityService == nil {
				httpx.JSON(w, http.StatusOK, map[string]any{"configured": false})
				return
			}

			value, found, err := identityService.Get(request.Context(), site.SlugFromRequest(cfg, request))

			if err != nil {
				logger.Error("load public site identity", "error", err)
				httpx.Error(w, http.StatusInternalServerError, "IDENTITY_LOAD_FAILED", "读取站点身份失败。")
				return
			}

			httpx.JSON(w, http.StatusOK, map[string]any{
				"configured": found,
				"identity":   value,
			})
		})
		r.Get("/site/layout", func(w http.ResponseWriter, request *http.Request) {
			if layoutService == nil {
				httpx.JSON(w, http.StatusOK, map[string]any{"configured": false})
				return
			}

			value, found, err := layoutService.Get(request.Context(), site.SlugFromRequest(cfg, request))

			if err != nil {
				logger.Error("load public site layout", "error", err)
				httpx.Error(w, http.StatusInternalServerError, "LAYOUT_LOAD_FAILED", "读取首页布局失败。")
				return
			}

			httpx.JSON(w, http.StatusOK, map[string]any{
				"configured": found,
				"layout":     value,
			})
		})
		r.Post("/chat/stream", chat.StreamHandler(logger, resolveProvider))

		if authService != nil {
			authHandler := auth.NewHandler(authService, platformService, !cfg.IsDevelopment(), cfg.IsDevelopment())
			authMiddleware := auth.NewMiddleware(authService, cfg.AdminToken, cfg.SiteSlug)
			authLimiter := ratelimit.NewWithProvider(func(ctx context.Context) (int, time.Duration) {
				return platformService.AuthRateLimit(ctx)
			}, 20, time.Minute)

			r.With(authLimiter.Middleware).Post("/auth/register", authHandler.Register)
			r.With(authLimiter.Middleware).Post("/auth/login", authHandler.Login)
			r.Post("/auth/logout", authHandler.Logout)
			r.Get("/auth/session", authHandler.Session)
			r.With(authLimiter.Middleware).Post("/auth/verify-email", authHandler.VerifyEmail)
			r.With(authLimiter.Middleware).Post("/auth/send-verification", authHandler.SendVerification)
			r.With(authLimiter.Middleware).Post("/auth/forgot-password", authHandler.ForgotPassword)
			r.With(authLimiter.Middleware).Post("/auth/reset-password", authHandler.ResetPassword)
			r.Get("/auth/oauth/providers", authHandler.ListOAuthProviders)
			r.Get("/auth/oauth/{provider}/start", authHandler.StartOAuthLogin)
			r.Get("/auth/oauth/{provider}/callback", authHandler.OAuthLoginCallback)
			r.Get("/auth/invitations/{token}", authHandler.Invitation)
			r.Post("/auth/invitations/{token}/accept", authHandler.AcceptInvitation)
			r.Get("/me/sites", authHandler.ListSites)
			r.Post("/me/sites", authHandler.CreateSite)

			if settingsService != nil {
				adminHandler := admin.NewHandler(
					settingsService,
					identityService,
					layoutService,
					quota.NewClient(),
					historyStore,
					notifyService,
					platformService,
					authService,
					admin.Config{
						SiteSlug:         cfg.SiteSlug,
						QuotaSystemToken: cfg.AI.NewAPISystemToken,
						QuotaUserID:      cfg.AI.NewAPIUserID,
						PublicBaseURL:    cfg.PublicBaseURL,
						WebBaseURL:       cfg.WebBaseURL,
					},
					logger,
				)

				r.Get("/oauth/callback", adminHandler.OAuthCallback)

				r.Route("/admin", func(r chi.Router) {
					r.Use(authMiddleware.RequireSite)
					r.Get("/ai-settings", adminHandler.Get)
					r.Put("/ai-settings", adminHandler.Put)
					r.Post("/ai-settings/test", adminHandler.Test)
					r.Get("/identity", adminHandler.GetIdentity)
					r.Put("/identity", adminHandler.PutIdentity)
					r.Get("/layout", adminHandler.GetLayout)
					r.Put("/layout", adminHandler.PutLayout)
					r.Get("/quota", adminHandler.GetQuota)
					r.Get("/quota/history", adminHandler.GetQuotaHistory)
					r.Get("/notifications", adminHandler.GetNotifications)
					r.Put("/notifications", adminHandler.PutNotifications)
					r.Post("/notifications/test", adminHandler.TestNotification)
					r.Post("/oauth/start", adminHandler.StartOAuth)
					r.Get("/system", adminHandler.GetSystem)
					r.Put("/system", adminHandler.PutSystem)
					r.Post("/system/test-email", adminHandler.TestSystemEmail)
					r.Get("/members", adminHandler.GetMembers)
					r.Post("/members/invite", adminHandler.InviteMember)
					r.Patch("/members/{userID}", adminHandler.UpdateMember)
					r.Delete("/members/{userID}", adminHandler.RemoveMember)
				})
			}
		}
	})

	return router
}

func startQuotaMaintenance(history quota.HistoryStore, logger *slog.Logger) {
	if history == nil {
		return
	}

	go func() {
		prune := func() {
			ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
			defer cancel()

			before := time.Now().UTC().AddDate(0, 0, -quota.RetentionDays)
			removed, err := history.Prune(ctx, before)

			if err != nil {
				logger.Warn("prune quota snapshots failed", "error", err)
				return
			}

			if removed > 0 {
				logger.Info("pruned quota snapshots", "count", removed, "before", before)
			}
		}

		prune()

		ticker := time.NewTicker(6 * time.Hour)
		defer ticker.Stop()

		for range ticker.C {
			prune()
		}
	}()
}
