package admin

import (
	"crypto/subtle"
	"encoding/json"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"

	"dreamsite/backend/internal/httpx"
	"dreamsite/backend/internal/identity"
	"dreamsite/backend/internal/layout"
	"dreamsite/backend/internal/quota"
	"dreamsite/backend/internal/settings"
)

type Handler struct {
	service          *settings.Service
	identityService  *identity.Service
	layoutService    *layout.Service
	quotaClient      *quota.Client
	quotaHistory     quota.HistoryStore
	quotaSystemToken string
	quotaUserID      string
	siteSlug         string
	logger           *slog.Logger
}

func NewHandler(
	service *settings.Service,
	identityService *identity.Service,
	layoutService *layout.Service,
	quotaClient *quota.Client,
	quotaHistory quota.HistoryStore,
	quotaSystemToken string,
	quotaUserID string,
	siteSlug string,
	logger *slog.Logger,
) *Handler {
	return &Handler{
		service:          service,
		identityService:  identityService,
		layoutService:    layoutService,
		quotaClient:      quotaClient,
		quotaHistory:     quotaHistory,
		quotaSystemToken: quotaSystemToken,
		quotaUserID:      quotaUserID,
		siteSlug:         siteSlug,
		logger:           logger,
	}
}

type settingsResponse struct {
	settings.Public
	Configured bool `json:"configured"`
}

func (h *Handler) Get(w http.ResponseWriter, r *http.Request) {
	public, found, err := h.service.Public(r.Context(), h.siteSlug)

	if err != nil {
		h.logger.Error("load AI settings", "error", err)
		httpx.Error(w, http.StatusInternalServerError, "SETTINGS_LOAD_FAILED", "读取 AI 配置失败。")
		return
	}

	if !found {
		public = settings.Public{SiteSlug: h.siteSlug}
	}

	httpx.JSON(w, http.StatusOK, settingsResponse{
		Public:     public,
		Configured: found,
	})
}

func (h *Handler) Put(w http.ResponseWriter, r *http.Request) {
	var input settings.SaveInput

	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&input); err != nil {
		httpx.Error(w, http.StatusBadRequest, "INVALID_BODY", "请求体不是合法的 JSON。")
		return
	}

	public, err := h.service.Save(r.Context(), h.siteSlug, input)

	if err != nil {
		httpx.Error(w, http.StatusBadRequest, "SETTINGS_INVALID", err.Error())
		return
	}

	h.logger.Info("AI settings updated",
		"site", h.siteSlug,
		"provider", public.Provider,
		"base_url", public.BaseURL,
		"model", public.Model,
		"has_api_key", public.HasAPIKey,
	)

	httpx.JSON(w, http.StatusOK, settingsResponse{
		Public:     public,
		Configured: true,
	})
}

type identityResponse struct {
	Configured bool              `json:"configured"`
	Identity   identity.Identity `json:"identity"`
}

func (h *Handler) GetIdentity(w http.ResponseWriter, r *http.Request) {
	if h.identityService == nil {
		httpx.Error(w, http.StatusServiceUnavailable, "IDENTITY_DISABLED", "身份配置服务未启用。")
		return
	}

	value, found, err := h.identityService.Get(r.Context(), h.siteSlug)

	if err != nil {
		h.logger.Error("load site identity", "error", err)
		httpx.Error(w, http.StatusInternalServerError, "IDENTITY_LOAD_FAILED", "读取订单身份配置失败。")
		return
	}

	httpx.JSON(w, http.StatusOK, identityResponse{
		Configured: found,
		Identity:   value,
	})
}

func (h *Handler) PutIdentity(w http.ResponseWriter, r *http.Request) {
	if h.identityService == nil {
		httpx.Error(w, http.StatusServiceUnavailable, "IDENTITY_DISABLED", "身份配置服务未启用。")
		return
	}

	var input identity.Identity

	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&input); err != nil {
		httpx.Error(w, http.StatusBadRequest, "INVALID_BODY", "请求体不是合法的 JSON。")
		return
	}

	value, err := h.identityService.Save(r.Context(), h.siteSlug, input)

	if err != nil {
		httpx.Error(w, http.StatusBadRequest, "IDENTITY_INVALID", err.Error())
		return
	}

	h.logger.Info("site identity updated",
		"site", h.siteSlug,
		"user", value.User.DisplayName,
		"character", value.Character.Name,
	)

	httpx.JSON(w, http.StatusOK, identityResponse{
		Configured: true,
		Identity:   value,
	})
}

type layoutResponse struct {
	Configured bool          `json:"configured"`
	Layout     layout.Layout `json:"layout"`
}

func (h *Handler) GetLayout(w http.ResponseWriter, r *http.Request) {
	if h.layoutService == nil {
		httpx.Error(w, http.StatusServiceUnavailable, "LAYOUT_DISABLED", "布局服务未启用。")
		return
	}

	value, found, err := h.layoutService.Get(r.Context(), h.siteSlug)

	if err != nil {
		h.logger.Error("load site layout", "error", err)
		httpx.Error(w, http.StatusInternalServerError, "LAYOUT_LOAD_FAILED", "读取首页布局失败。")
		return
	}

	httpx.JSON(w, http.StatusOK, layoutResponse{
		Configured: found,
		Layout:     value,
	})
}

func (h *Handler) PutLayout(w http.ResponseWriter, r *http.Request) {
	if h.layoutService == nil {
		httpx.Error(w, http.StatusServiceUnavailable, "LAYOUT_DISABLED", "布局服务未启用。")
		return
	}

	var input layout.Layout

	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&input); err != nil {
		httpx.Error(w, http.StatusBadRequest, "INVALID_BODY", "请求体不是合法的 JSON。")
		return
	}

	value, err := h.layoutService.Save(r.Context(), h.siteSlug, input)

	if err != nil {
		httpx.Error(w, http.StatusBadRequest, "LAYOUT_INVALID", err.Error())
		return
	}

	h.logger.Info("site layout updated", "site", h.siteSlug, "tiles", len(value.Tiles))

	httpx.JSON(w, http.StatusOK, layoutResponse{
		Configured: true,
		Layout:     value,
	})
}

func (h *Handler) GetQuota(w http.ResponseWriter, r *http.Request) {
	if h.quotaClient == nil || h.service == nil {
		httpx.Error(w, http.StatusServiceUnavailable, "QUOTA_DISABLED", "余量查询未启用。")
		return
	}

	resolved, found, err := h.service.Resolve(r.Context(), h.siteSlug)

	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "QUOTA_SETTINGS_FAILED", "读取 AI 配置失败。")
		return
	}

	if !found || resolved.BaseURL == "" {
		httpx.Error(w, http.StatusBadRequest, "QUOTA_NOT_CONFIGURED", "还没有配置 AI 供应商。")
		return
	}

	systemToken := resolved.SystemToken
	userID := resolved.NewAPIUserID

	if systemToken == "" {
		systemToken = h.quotaSystemToken
	}

	if userID == "" {
		userID = h.quotaUserID
	}

	if resolved.QuotaMode == "account" && (systemToken == "" || userID == "") {
		httpx.Error(w, http.StatusBadRequest, "QUOTA_ACCOUNT_NOT_CONFIGURED", "账户余额模式需要系统访问令牌和 New API 用户 ID。")
		return
	}

	if resolved.QuotaMode != "account" && resolved.APIKey == "" {
		httpx.Error(w, http.StatusBadRequest, "QUOTA_NO_CREDENTIAL", "缺少 AI API Key，无法查询余量。")
		return
	}

	snapshot, err := h.quotaClient.Fetch(r.Context(), quota.Request{
		BaseURL:     resolved.BaseURL,
		Mode:        resolved.QuotaMode,
		APIKey:      resolved.APIKey,
		SystemToken: systemToken,
		UserID:      userID,
	})

	if err != nil {
		h.logger.Warn("load AI quota", "site", h.siteSlug, "error", err)
		httpx.Error(w, http.StatusBadGateway, "QUOTA_UPSTREAM_FAILED", err.Error())
		return
	}

	if h.quotaHistory != nil {
		if err := h.quotaHistory.Append(r.Context(), h.siteSlug, snapshot); err != nil {
			h.logger.Warn("record quota snapshot", "site", h.siteSlug, "error", err)
		}
	}

	httpx.JSON(w, http.StatusOK, snapshot)
}

type quotaHistoryResponse struct {
	Days   int              `json:"days"`
	Source string           `json:"source"`
	Points []quota.Snapshot `json:"points"`
}

func (h *Handler) GetQuotaHistory(w http.ResponseWriter, r *http.Request) {
	days := 7

	if raw := strings.TrimSpace(r.URL.Query().Get("days")); raw != "" {
		if parsed, err := strconv.Atoi(raw); err == nil {
			days = parsed
		}
	}

	if days < 1 {
		days = 1
	}

	if days > 90 {
		days = 90
	}

	response := quotaHistoryResponse{Days: days, Points: []quota.Snapshot{}}

	if h.quotaHistory == nil {
		httpx.JSON(w, http.StatusOK, response)
		return
	}

	since := time.Now().UTC().AddDate(0, 0, -days)
	points, err := h.quotaHistory.List(r.Context(), h.siteSlug, since, 500)

	if err != nil {
		h.logger.Error("load quota history", "site", h.siteSlug, "error", err)
		httpx.Error(w, http.StatusInternalServerError, "QUOTA_HISTORY_FAILED", "读取余量历史失败。")
		return
	}

	if len(points) > 0 {
		response.Source = points[len(points)-1].Source
	}

	response.Points = points

	httpx.JSON(w, http.StatusOK, response)
}

func (h *Handler) Test(w http.ResponseWriter, r *http.Request) {
	var input settings.SaveInput

	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&input); err != nil {
		httpx.Error(w, http.StatusBadRequest, "INVALID_BODY", "请求体不是合法的 JSON。")
		return
	}

	result, err := h.service.Test(r.Context(), h.siteSlug, input)

	if err != nil {
		h.logger.Warn("AI provider test failed", "site", h.siteSlug, "base_url", input.BaseURL, "error", err)
		httpx.JSON(w, http.StatusOK, map[string]any{
			"ok":    false,
			"error": err.Error(),
		})
		return
	}

	httpx.JSON(w, http.StatusOK, result)
}

func RequireToken(token string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if strings.TrimSpace(token) == "" {
				httpx.Error(w, http.StatusServiceUnavailable, "ADMIN_DISABLED", "管理功能未启用：请设置 DS_ADMIN_TOKEN。")
				return
			}

			provided := strings.TrimSpace(r.Header.Get("X-Admin-Token"))

			if provided == "" {
				authorization := strings.TrimSpace(r.Header.Get("Authorization"))

				if strings.HasPrefix(strings.ToLower(authorization), "bearer ") {
					provided = strings.TrimSpace(authorization[7:])
				}
			}

			if subtle.ConstantTimeCompare([]byte(provided), []byte(token)) != 1 {
				httpx.Error(w, http.StatusUnauthorized, "ADMIN_UNAUTHORIZED", "管理令牌无效。")
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}
