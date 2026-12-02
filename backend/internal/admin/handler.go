package admin

import (
	"crypto/subtle"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"dreamsite/backend/internal/auth"
	"dreamsite/backend/internal/httpx"
	"dreamsite/backend/internal/identity"
	"dreamsite/backend/internal/layout"
	"dreamsite/backend/internal/notify"
	"dreamsite/backend/internal/platform"
	"dreamsite/backend/internal/quota"
	"dreamsite/backend/internal/settings"

	"github.com/go-chi/chi/v5"
)

type Config struct {
	SiteSlug         string
	QuotaSystemToken string
	QuotaUserID      string
	PublicBaseURL    string
	WebBaseURL       string
}

type Handler struct {
	service          *settings.Service
	identityService  *identity.Service
	layoutService    *layout.Service
	quotaClient      *quota.Client
	quotaHistory     quota.HistoryStore
	notifyService    *notify.Service
	platformService  *platform.Service
	authService      *auth.Service
	quotaSystemToken string
	quotaUserID      string
	siteSlug         string
	publicBaseURL    string
	webBaseURL       string
	logger           *slog.Logger
}

func NewHandler(
	service *settings.Service,
	identityService *identity.Service,
	layoutService *layout.Service,
	quotaClient *quota.Client,
	quotaHistory quota.HistoryStore,
	notifyService *notify.Service,
	platformService *platform.Service,
	authService *auth.Service,
	cfg Config,
	logger *slog.Logger,
) *Handler {
	return &Handler{
		service:          service,
		identityService:  identityService,
		layoutService:    layoutService,
		quotaClient:      quotaClient,
		quotaHistory:     quotaHistory,
		notifyService:    notifyService,
		platformService:  platformService,
		authService:      authService,
		quotaSystemToken: cfg.QuotaSystemToken,
		quotaUserID:      cfg.QuotaUserID,
		siteSlug:         cfg.SiteSlug,
		publicBaseURL:    cfg.PublicBaseURL,
		webBaseURL:       cfg.WebBaseURL,
		logger:           logger,
	}
}

type settingsResponse struct {
	settings.Public
	Configured bool `json:"configured"`
}

func (h *Handler) Get(w http.ResponseWriter, r *http.Request) {
	if !h.requireSiteRole(w, r, "owner") {
		return
	}

	public, found, err := h.service.Public(r.Context(), h.siteSlugFor(r))

	if err != nil {
		h.logger.Error("load AI settings", "error", err)
		httpx.Error(w, http.StatusInternalServerError, "SETTINGS_LOAD_FAILED", "读取 AI 配置失败。")
		return
	}

	if !found {
		public = settings.Public{SiteSlug: h.siteSlugFor(r)}
	}

	httpx.JSON(w, http.StatusOK, settingsResponse{
		Public:     public,
		Configured: found,
	})
}

func (h *Handler) Put(w http.ResponseWriter, r *http.Request) {
	if !h.requireSiteRole(w, r, "owner") {
		return
	}

	var input settings.SaveInput

	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&input); err != nil {
		httpx.Error(w, http.StatusBadRequest, "INVALID_BODY", "请求体不是合法的 JSON。")
		return
	}

	public, err := h.service.Save(r.Context(), h.siteSlugFor(r), input)

	if err != nil {
		httpx.Error(w, http.StatusBadRequest, "SETTINGS_INVALID", err.Error())
		return
	}

	h.logger.Info("AI settings updated",
		"site", h.siteSlugFor(r),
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

	value, found, err := h.identityService.Get(r.Context(), h.siteSlugFor(r))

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
	if !h.requireSiteRole(w, r, "owner", "editor") {
		return
	}

	if h.identityService == nil {
		httpx.Error(w, http.StatusServiceUnavailable, "IDENTITY_DISABLED", "身份配置服务未启用。")
		return
	}

	var input identity.Identity

	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&input); err != nil {
		httpx.Error(w, http.StatusBadRequest, "INVALID_BODY", "请求体不是合法的 JSON。")
		return
	}

	value, err := h.identityService.Save(r.Context(), h.siteSlugFor(r), input)

	if err != nil {
		httpx.Error(w, http.StatusBadRequest, "IDENTITY_INVALID", err.Error())
		return
	}

	h.logger.Info("site identity updated",
		"site", h.siteSlugFor(r),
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

	value, found, err := h.layoutService.Get(r.Context(), h.siteSlugFor(r))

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
	if !h.requireSiteRole(w, r, "owner", "editor") {
		return
	}

	if h.layoutService == nil {
		httpx.Error(w, http.StatusServiceUnavailable, "LAYOUT_DISABLED", "布局服务未启用。")
		return
	}

	var input layout.Layout

	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&input); err != nil {
		httpx.Error(w, http.StatusBadRequest, "INVALID_BODY", "请求体不是合法的 JSON。")
		return
	}

	value, err := h.layoutService.Save(r.Context(), h.siteSlugFor(r), input)

	if err != nil {
		httpx.Error(w, http.StatusBadRequest, "LAYOUT_INVALID", err.Error())
		return
	}

	h.logger.Info("site layout updated", "site", h.siteSlugFor(r), "tiles", len(value.Tiles))

	httpx.JSON(w, http.StatusOK, layoutResponse{
		Configured: true,
		Layout:     value,
	})
}

func (h *Handler) GetQuota(w http.ResponseWriter, r *http.Request) {
	if !h.requireSiteRole(w, r, "owner") {
		return
	}

	if h.quotaClient == nil || h.service == nil {
		httpx.Error(w, http.StatusServiceUnavailable, "QUOTA_DISABLED", "余量查询未启用。")
		return
	}

	resolved, found, err := h.service.Resolve(r.Context(), h.siteSlugFor(r))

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
		h.logger.Warn("load AI quota", "site", h.siteSlugFor(r), "error", err)
		httpx.Error(w, http.StatusBadGateway, "QUOTA_UPSTREAM_FAILED", err.Error())
		return
	}

	if h.quotaHistory != nil {
		if err := h.quotaHistory.Append(r.Context(), h.siteSlugFor(r), snapshot); err != nil {
			h.logger.Warn("record quota snapshot", "site", h.siteSlugFor(r), "error", err)
		}
	}

	if h.notifyService != nil {
		result, err := h.notifyService.Evaluate(r.Context(), h.siteSlugFor(r), snapshot)

		if err != nil {
			h.logger.Warn("evaluate quota notification", "site", h.siteSlugFor(r), "error", err)
		} else if len(result.Sent) > 0 {
			h.logger.Info("quota notification sent", "site", h.siteSlugFor(r), "channels", result.Sent)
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
	if !h.requireSiteRole(w, r, "owner") {
		return
	}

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

	var (
		points []quota.Snapshot
		err    error
	)

	if days > quota.RetentionDays {
		points, err = h.quotaHistory.ListDaily(r.Context(), h.siteSlugFor(r), since, 500)
	} else {
		points, err = h.quotaHistory.List(r.Context(), h.siteSlugFor(r), since, 500)
	}

	if err != nil {
		h.logger.Error("load quota history", "site", h.siteSlugFor(r), "error", err)
		httpx.Error(w, http.StatusInternalServerError, "QUOTA_HISTORY_FAILED", "读取余量历史失败。")
		return
	}

	if len(points) > 0 {
		response.Source = points[len(points)-1].Source
	}

	response.Points = points

	httpx.JSON(w, http.StatusOK, response)
}

type notificationsResponse struct {
	notify.Public
	Configured bool `json:"configured"`
}

func (h *Handler) GetNotifications(w http.ResponseWriter, r *http.Request) {
	if !h.requireSiteRole(w, r, "owner") {
		return
	}

	if h.notifyService == nil {
		httpx.Error(w, http.StatusServiceUnavailable, "NOTIFICATIONS_DISABLED", "通知服务未启用。")
		return
	}

	public, found, err := h.notifyService.Public(r.Context(), h.siteSlugFor(r))

	if err != nil {
		h.logger.Error("load notification settings", "error", err)
		httpx.Error(w, http.StatusInternalServerError, "NOTIFICATIONS_LOAD_FAILED", "读取通知配置失败。")
		return
	}

	if !found {
		public = notify.Public{
			SiteSlug:        h.siteSlugFor(r),
			LowThreshold:    5,
			CooldownMinutes: 60,
			WebhookFormat:   "generic",
			EmailRecipients: []string{},
		}
	}

	httpx.JSON(w, http.StatusOK, notificationsResponse{Public: public, Configured: found})
}

func (h *Handler) PutNotifications(w http.ResponseWriter, r *http.Request) {
	if !h.requireSiteRole(w, r, "owner") {
		return
	}

	if h.notifyService == nil {
		httpx.Error(w, http.StatusServiceUnavailable, "NOTIFICATIONS_DISABLED", "通知服务未启用。")
		return
	}

	var input notify.SaveInput

	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&input); err != nil {
		httpx.Error(w, http.StatusBadRequest, "INVALID_BODY", "请求体不是合法的 JSON。")
		return
	}

	public, err := h.notifyService.Save(r.Context(), h.siteSlugFor(r), input)

	if err != nil {
		httpx.Error(w, http.StatusBadRequest, "NOTIFICATIONS_INVALID", err.Error())
		return
	}

	h.logger.Info("notification settings updated",
		"site", h.siteSlugFor(r),
		"enabled", public.Enabled,
		"has_webhook", public.HasWebhook,
		"recipients", len(public.EmailRecipients),
	)

	httpx.JSON(w, http.StatusOK, notificationsResponse{Public: public, Configured: true})
}

type notificationTestResponse struct {
	OK     bool          `json:"ok"`
	Result notify.Result `json:"result"`
	Error  string        `json:"error,omitempty"`
}

func (h *Handler) TestNotification(w http.ResponseWriter, r *http.Request) {
	if !h.requireSiteRole(w, r, "owner") {
		return
	}

	if h.notifyService == nil {
		httpx.Error(w, http.StatusServiceUnavailable, "NOTIFICATIONS_DISABLED", "通知服务未启用。")
		return
	}

	result, err := h.notifyService.Test(r.Context(), h.siteSlugFor(r))

	if err != nil {
		httpx.JSON(w, http.StatusOK, notificationTestResponse{OK: false, Result: result, Error: err.Error()})
		return
	}

	httpx.JSON(w, http.StatusOK, notificationTestResponse{OK: true, Result: result})
}

func (h *Handler) StartOAuth(w http.ResponseWriter, r *http.Request) {
	if !h.requireSiteRole(w, r, "owner") {
		return
	}

	if h.service == nil {
		httpx.Error(w, http.StatusServiceUnavailable, "OAUTH_DISABLED", "OAuth 授权未启用。")
		return
	}

	redirectURL := h.publicBaseURL + "/api/v1/oauth/callback"
	authorizeURL, err := h.service.StartOAuth(r.Context(), h.siteSlugFor(r), redirectURL)

	if err != nil {
		httpx.Error(w, http.StatusBadRequest, "OAUTH_START_FAILED", err.Error())
		return
	}

	httpx.JSON(w, http.StatusOK, map[string]string{"authorizeUrl": authorizeURL})
}

func (h *Handler) OAuthCallback(w http.ResponseWriter, r *http.Request) {
	target := h.webBaseURL + "/manage"

	if h.service == nil {
		http.Redirect(w, r, target+"?oauth=error&message="+url.QueryEscape("OAuth 授权未启用"), http.StatusFound)
		return
	}

	query := r.URL.Query()

	if message := strings.TrimSpace(query.Get("error_description")); message != "" {
		http.Redirect(w, r, target+"?oauth=error&message="+url.QueryEscape(message), http.StatusFound)
		return
	}

	if message := strings.TrimSpace(query.Get("error")); message != "" {
		http.Redirect(w, r, target+"?oauth=error&message="+url.QueryEscape(message), http.StatusFound)
		return
	}

	err := h.service.CompleteOAuth(
		r.Context(),
		h.siteSlugFor(r),
		strings.TrimSpace(query.Get("code")),
		strings.TrimSpace(query.Get("state")),
	)

	if err != nil {
		h.logger.Warn("OAuth callback failed", "site", h.siteSlugFor(r), "error", err)
		http.Redirect(w, r, target+"?oauth=error&message="+url.QueryEscape(err.Error()), http.StatusFound)
		return
	}

	h.logger.Info("OAuth binding connected", "site", h.siteSlugFor(r))
	http.Redirect(w, r, target+"?oauth=success", http.StatusFound)
}

func (h *Handler) Test(w http.ResponseWriter, r *http.Request) {
	if !h.requireSiteRole(w, r, "owner") {
		return
	}

	var input settings.SaveInput

	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&input); err != nil {
		httpx.Error(w, http.StatusBadRequest, "INVALID_BODY", "请求体不是合法的 JSON。")
		return
	}

	result, err := h.service.Test(r.Context(), h.siteSlugFor(r), input)

	if err != nil {
		h.logger.Warn("AI provider test failed", "site", h.siteSlugFor(r), "base_url", input.BaseURL, "error", err)
		httpx.JSON(w, http.StatusOK, map[string]any{
			"ok":    false,
			"error": err.Error(),
		})
		return
	}

	httpx.JSON(w, http.StatusOK, result)
}

func (h *Handler) siteSlugFor(r *http.Request) string {
	if info, ok := auth.SiteFromContext(r.Context()); ok && strings.TrimSpace(info.Slug) != "" {
		return info.Slug
	}

	return h.siteSlug
}

func (h *Handler) requirePlatformAdmin(w http.ResponseWriter, r *http.Request) bool {
	info, ok := auth.SiteFromContext(r.Context())

	if !ok || info.Role != "platform_admin" {
		httpx.Error(w, http.StatusForbidden, "PLATFORM_ADMIN_REQUIRED", "平台设置需要平台管理令牌。")
		return false
	}

	return true
}

func (h *Handler) requireSiteRole(w http.ResponseWriter, r *http.Request, roles ...string) bool {
	info, ok := auth.SiteFromContext(r.Context())

	if !ok {
		httpx.Error(w, http.StatusUnauthorized, "NOT_AUTHENTICATED", "请先登录。")
		return false
	}

	if info.Role == "platform_admin" {
		return true
	}

	for _, role := range roles {
		if info.Role == role {
			return true
		}
	}

	httpx.Error(w, http.StatusForbidden, "ROLE_REQUIRED", "当前角色没有这个操作权限。")
	return false
}

type systemResponse struct {
	platform.Public
	Configured bool `json:"configured"`
}

func (h *Handler) GetSystem(w http.ResponseWriter, r *http.Request) {
	if !h.requirePlatformAdmin(w, r) {
		return
	}

	if h.platformService == nil {
		httpx.Error(w, http.StatusServiceUnavailable, "SYSTEM_DISABLED", "平台设置未启用。")
		return
	}

	public, found, err := h.platformService.Public(r.Context())

	if err != nil {
		h.logger.Error("load platform settings", "error", err)
		httpx.Error(w, http.StatusInternalServerError, "SYSTEM_LOAD_FAILED", "读取平台设置失败。")
		return
	}

	httpx.JSON(w, http.StatusOK, systemResponse{Public: public, Configured: found})
}

func (h *Handler) PutSystem(w http.ResponseWriter, r *http.Request) {
	if !h.requirePlatformAdmin(w, r) {
		return
	}

	if h.platformService == nil {
		httpx.Error(w, http.StatusServiceUnavailable, "SYSTEM_DISABLED", "平台设置未启用。")
		return
	}

	var input platform.SaveInput

	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&input); err != nil {
		httpx.Error(w, http.StatusBadRequest, "INVALID_BODY", "请求体不是合法的 JSON。")
		return
	}

	public, err := h.platformService.Save(r.Context(), input)

	if err != nil {
		httpx.Error(w, http.StatusBadRequest, "SYSTEM_INVALID", err.Error())
		return
	}

	h.logger.Info("platform settings updated",
		"smtp_host", public.SMTPHost,
		"email_verification", public.EmailVerificationEnabled,
	)

	httpx.JSON(w, http.StatusOK, systemResponse{Public: public, Configured: true})
}

type testEmailInput struct {
	To string `json:"to"`
}

func (h *Handler) TestSystemEmail(w http.ResponseWriter, r *http.Request) {
	if !h.requirePlatformAdmin(w, r) {
		return
	}

	if h.platformService == nil {
		httpx.Error(w, http.StatusServiceUnavailable, "SYSTEM_DISABLED", "平台设置未启用。")
		return
	}

	var input testEmailInput

	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&input); err != nil {
		httpx.Error(w, http.StatusBadRequest, "INVALID_BODY", "请求体不是合法的 JSON。")
		return
	}

	to := strings.TrimSpace(input.To)

	if to == "" || !strings.Contains(to, "@") {
		httpx.Error(w, http.StatusBadRequest, "INVALID_EMAIL", "请输入有效的收件邮箱。")
		return
	}

	err := h.platformService.SendEmail(
		r.Context(),
		[]string{to},
		"DreamSite SMTP 测试",
		"这是一封来自 DreamSite 管理后台的测试邮件。\n\n如果你收到它，说明 SMTP 配置可用。",
	)

	if err != nil {
		httpx.JSON(w, http.StatusOK, map[string]any{"ok": false, "error": err.Error()})
		return
	}

	httpx.JSON(w, http.StatusOK, map[string]any{"ok": true})
}

type membersResponse struct {
	Members     []auth.Member     `json:"members"`
	Invitations []auth.Invitation `json:"invitations"`
	Site        string            `json:"site"`
}

func (h *Handler) GetMembers(w http.ResponseWriter, r *http.Request) {
	if !h.requireSiteRole(w, r, "owner") {
		return
	}

	siteSlug := h.siteSlugFor(r)
	members, err := h.serviceMembers(r, siteSlug)

	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "MEMBERS_LOAD_FAILED", "读取站点成员失败。")
		return
	}

	invitations, err := h.invitations(r, siteSlug)

	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "INVITATIONS_LOAD_FAILED", "读取邀请失败。")
		return
	}

	httpx.JSON(w, http.StatusOK, membersResponse{Members: members, Invitations: invitations, Site: siteSlug})
}

func (h *Handler) serviceMembers(r *http.Request, siteSlug string) ([]auth.Member, error) {
	if h.authService == nil {
		return nil, nil
	}

	return h.authService.ListMembers(r.Context(), siteSlug)
}

func (h *Handler) invitations(r *http.Request, siteSlug string) ([]auth.Invitation, error) {
	if h.authService == nil {
		return nil, nil
	}

	return h.authService.ListInvitations(r.Context(), siteSlug)
}

type inviteMemberInput struct {
	Email string `json:"email"`
	Role  string `json:"role"`
}

func (h *Handler) InviteMember(w http.ResponseWriter, r *http.Request) {
	if !h.requireSiteRole(w, r, "owner") {
		return
	}

	if h.authService == nil {
		httpx.Error(w, http.StatusServiceUnavailable, "AUTH_DISABLED", "账号服务未启用。")
		return
	}

	var input inviteMemberInput

	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&input); err != nil {
		httpx.Error(w, http.StatusBadRequest, "INVALID_BODY", "请求体不是合法的 JSON。")
		return
	}

	info, _ := auth.SiteFromContext(r.Context())
	siteSlug := h.siteSlugFor(r)
	added, token, err := h.authService.InviteMember(r.Context(), siteSlug, input.Email, input.Role, info.UserID)

	if err != nil {
		httpx.Error(w, http.StatusBadRequest, "INVITE_FAILED", err.Error())
		return
	}

	response := map[string]any{"ok": true, "added": added, "site": siteSlug}

	if !added && token != "" {
		inviteURL := ""
		emailSent := false

		if h.platformService != nil {
			settings, _, settingsErr := h.platformService.Public(r.Context())

			if settingsErr == nil {
				inviteURL = strings.TrimRight(settings.WebBaseURL, "/") + "/invite?token=" + url.QueryEscape(token)
				body := "你被邀请加入 DreamSite 站点「" + siteSlug + "」，角色为 " + input.Role + "。\n\n" +
					"打开下面的链接接受邀请（7 天内有效）：\n" + inviteURL + "\n\n" +
					"如果还不是 DreamSite 用户，请先使用这个邮箱注册。"

				if sendErr := h.platformService.SendEmail(
					r.Context(),
					[]string{input.Email},
					"DreamSite 站点邀请",
					body,
				); sendErr == nil {
					emailSent = true
				}
			}
		}

		response["inviteUrl"] = inviteURL
		response["emailSent"] = emailSent
		response["devToken"] = token
	}

	h.logger.Info("site member invitation", "site", siteSlug, "email", input.Email, "role", input.Role, "added", added)
	httpx.JSON(w, http.StatusOK, response)
}

type memberRoleInput struct {
	Role string `json:"role"`
}

func (h *Handler) UpdateMember(w http.ResponseWriter, r *http.Request) {
	if !h.requireSiteRole(w, r, "owner") {
		return
	}

	if h.authService == nil {
		httpx.Error(w, http.StatusServiceUnavailable, "AUTH_DISABLED", "账号服务未启用。")
		return
	}

	var input memberRoleInput

	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&input); err != nil {
		httpx.Error(w, http.StatusBadRequest, "INVALID_BODY", "请求体不是合法的 JSON。")
		return
	}

	userID := strings.TrimSpace(chi.URLParam(r, "userID"))

	if err := h.authService.UpdateMemberRole(r.Context(), h.siteSlugFor(r), userID, input.Role); err != nil {
		httpx.Error(w, http.StatusBadRequest, "MEMBER_UPDATE_FAILED", err.Error())
		return
	}

	httpx.JSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (h *Handler) RemoveMember(w http.ResponseWriter, r *http.Request) {
	if !h.requireSiteRole(w, r, "owner") {
		return
	}

	if h.authService == nil {
		httpx.Error(w, http.StatusServiceUnavailable, "AUTH_DISABLED", "账号服务未启用。")
		return
	}

	userID := strings.TrimSpace(chi.URLParam(r, "userID"))

	if err := h.authService.RemoveMember(r.Context(), h.siteSlugFor(r), userID); err != nil {
		httpx.Error(w, http.StatusBadRequest, "MEMBER_REMOVE_FAILED", err.Error())
		return
	}

	httpx.JSON(w, http.StatusOK, map[string]any{"ok": true})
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

			next.ServeHTTP(w, r.WithContext(auth.WithSite(r.Context(), auth.SiteInfo{
				Role: "platform_admin",
			})))
		})
	}
}
