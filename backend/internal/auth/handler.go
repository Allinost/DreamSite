package auth

import (
	"encoding/json"
	"net/http"
	"net/url"
	"strings"
	"time"

	"dreamsite/backend/internal/httpx"
	"dreamsite/backend/internal/platform"
)

type Handler struct {
	service       *Service
	platform      *platform.Service
	secureCookies bool
	isDevelopment bool
}

func NewHandler(service *Service, platformService *platform.Service, secureCookies bool, isDevelopment bool) *Handler {
	return &Handler{
		service:       service,
		platform:      platformService,
		secureCookies: secureCookies,
		isDevelopment: isDevelopment,
	}
}

type authResponse struct {
	Authenticated bool   `json:"authenticated"`
	User          User   `json:"user"`
	Sites         []Site `json:"sites"`
	EmailSent     bool   `json:"emailSent,omitempty"`
	ActionURL     string `json:"actionUrl,omitempty"`
}

type credentialsInput struct {
	Email       string `json:"email"`
	Password    string `json:"password"`
	DisplayName string `json:"displayName"`
}

func (h *Handler) Register(w http.ResponseWriter, r *http.Request) {
	var input credentialsInput

	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&input); err != nil {
		httpx.Error(w, http.StatusBadRequest, "INVALID_BODY", "请求体不是合法的 JSON。")
		return
	}

	token, user, sites, err := h.service.Register(r.Context(), input.Email, input.Password, input.DisplayName)

	if err != nil {
		httpx.Error(w, http.StatusBadRequest, "REGISTER_FAILED", err.Error())
		return
	}

	h.setSession(w, token)
	emailSent, actionURL := h.sendVerification(r, user)
	httpx.JSON(w, http.StatusOK, authResponse{
		Authenticated: true,
		User:          user,
		Sites:         sites,
		EmailSent:     emailSent,
		ActionURL:     actionURL,
	})
}

func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	var input credentialsInput

	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&input); err != nil {
		httpx.Error(w, http.StatusBadRequest, "INVALID_BODY", "请求体不是合法的 JSON。")
		return
	}

	token, user, sites, err := h.service.Login(r.Context(), input.Email, input.Password)

	if err != nil {
		httpx.Error(w, http.StatusUnauthorized, "LOGIN_FAILED", err.Error())
		return
	}

	h.setSession(w, token)
	httpx.JSON(w, http.StatusOK, authResponse{Authenticated: true, User: user, Sites: sites})
}

func (h *Handler) Logout(w http.ResponseWriter, r *http.Request) {
	if cookie, err := r.Cookie(SessionCookieName); err == nil {
		_ = h.service.Logout(r.Context(), cookie.Value)
	}

	http.SetCookie(w, &http.Cookie{
		Name:     SessionCookieName,
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
		Secure:   h.secureCookies,
		SameSite: http.SameSiteLaxMode,
	})

	httpx.JSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (h *Handler) Session(w http.ResponseWriter, r *http.Request) {
	user, sites, ok, err := h.current(r)

	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "SESSION_FAILED", "读取会话失败。")
		return
	}

	if !ok {
		httpx.JSON(w, http.StatusOK, authResponse{Authenticated: false, Sites: []Site{}})
		return
	}

	httpx.JSON(w, http.StatusOK, authResponse{Authenticated: true, User: user, Sites: sites})
}

func (h *Handler) ListSites(w http.ResponseWriter, r *http.Request) {
	user, sites, ok, err := h.current(r)

	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "SITES_FAILED", "读取站点失败。")
		return
	}

	if !ok {
		httpx.Error(w, http.StatusUnauthorized, "NOT_AUTHENTICATED", "请先登录。")
		return
	}

	httpx.JSON(w, http.StatusOK, map[string]any{"user": user, "sites": sites})
}

type createSiteInput struct {
	Name string `json:"name"`
	Slug string `json:"slug"`
}

func (h *Handler) CreateSite(w http.ResponseWriter, r *http.Request) {
	user, sites, ok, err := h.current(r)

	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "SITES_FAILED", "读取站点失败。")
		return
	}

	if !ok {
		httpx.Error(w, http.StatusUnauthorized, "NOT_AUTHENTICATED", "请先登录。")
		return
	}

	var input createSiteInput

	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&input); err != nil {
		httpx.Error(w, http.StatusBadRequest, "INVALID_BODY", "请求体不是合法的 JSON。")
		return
	}

	site, err := h.service.CreateSite(r.Context(), user.ID, input.Name, input.Slug)

	if err != nil {
		httpx.Error(w, http.StatusBadRequest, "SITE_CREATE_FAILED", err.Error())
		return
	}

	sites = append(sites, site)

	httpx.JSON(w, http.StatusOK, map[string]any{"site": site, "sites": sites})
}

func (h *Handler) current(r *http.Request) (User, []Site, bool, error) {
	cookie, err := r.Cookie(SessionCookieName)

	if err != nil {
		return User{}, nil, false, nil
	}

	return h.service.Session(r.Context(), cookie.Value)
}

type tokenInput struct {
	Token string `json:"token"`
}

func (h *Handler) VerifyEmail(w http.ResponseWriter, r *http.Request) {
	var input tokenInput

	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&input); err != nil {
		httpx.Error(w, http.StatusBadRequest, "INVALID_BODY", "请求体不是合法的 JSON。")
		return
	}

	if err := h.service.VerifyEmail(r.Context(), input.Token); err != nil {
		httpx.Error(w, http.StatusBadRequest, "VERIFY_FAILED", err.Error())
		return
	}

	httpx.JSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (h *Handler) SendVerification(w http.ResponseWriter, r *http.Request) {
	user, _, ok, err := h.current(r)

	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "SESSION_FAILED", "读取会话失败。")
		return
	}

	if !ok {
		httpx.Error(w, http.StatusUnauthorized, "NOT_AUTHENTICATED", "请先登录。")
		return
	}

	emailSent, actionURL := h.sendVerification(r, user)

	httpx.JSON(w, http.StatusOK, map[string]any{
		"ok":        true,
		"emailSent": emailSent,
		"actionUrl": actionURL,
	})
}

type forgotPasswordInput struct {
	Email string `json:"email"`
}

func (h *Handler) ForgotPassword(w http.ResponseWriter, r *http.Request) {
	var input forgotPasswordInput

	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&input); err != nil {
		httpx.Error(w, http.StatusBadRequest, "INVALID_BODY", "请求体不是合法的 JSON。")
		return
	}

	token, found, err := h.service.RequestPasswordReset(r.Context(), input.Email)

	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "RESET_REQUEST_FAILED", "发送重置邮件失败。")
		return
	}

	emailSent := false
	actionURL := ""

	if found && h.platform != nil {
		settings, _, settingsErr := h.platform.Public(r.Context())

		if settingsErr == nil {
			link := strings.TrimRight(settings.WebBaseURL, "/") + "/reset-password?token=" + url.QueryEscape(token)
			body := "你正在重置 DreamSite 账号密码。\n\n" +
				"打开下面的链接设置新密码（30 分钟内有效）：\n" + link + "\n\n" +
				"如果不是你发起的，请忽略这封邮件。"

			if sendErr := h.platform.SendEmail(r.Context(), []string{input.Email}, "DreamSite 密码重置", body); sendErr == nil {
				emailSent = true
			} else if h.isDevelopment {
				actionURL = link
			}
		}
	} else if found && h.isDevelopment && h.platform != nil {
		settings, _, _ := h.platform.Public(r.Context())
		actionURL = strings.TrimRight(settings.WebBaseURL, "/") + "/reset-password?token=" + url.QueryEscape(token)
	}

	httpx.JSON(w, http.StatusOK, map[string]any{
		"ok":        true,
		"emailSent": emailSent,
		"actionUrl": actionURL,
	})
}

type resetPasswordInput struct {
	Token    string `json:"token"`
	Password string `json:"password"`
}

func (h *Handler) ResetPassword(w http.ResponseWriter, r *http.Request) {
	var input resetPasswordInput

	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&input); err != nil {
		httpx.Error(w, http.StatusBadRequest, "INVALID_BODY", "请求体不是合法的 JSON。")
		return
	}

	if err := h.service.ResetPassword(r.Context(), input.Token, input.Password); err != nil {
		httpx.Error(w, http.StatusBadRequest, "RESET_FAILED", err.Error())
		return
	}

	httpx.JSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (h *Handler) sendVerification(r *http.Request, user User) (bool, string) {
	if h.platform == nil {
		return false, ""
	}

	token, err := h.service.CreateEmailVerification(r.Context(), user.ID)

	if err != nil {
		return false, ""
	}

	settings, _, err := h.platform.Public(r.Context())

	if err != nil {
		return false, ""
	}

	link := strings.TrimRight(settings.WebBaseURL, "/") + "/verify-email?token=" + url.QueryEscape(token)
	body := "欢迎来到 DreamSite。\n\n" +
		"打开下面的链接验证你的邮箱（24 小时内有效）：\n" + link + "\n\n" +
		"如果不是你注册的，请忽略这封邮件。"

	if err := h.platform.SendEmail(r.Context(), []string{user.Email}, "验证你的 DreamSite 邮箱", body); err != nil {
		if h.isDevelopment {
			return false, link
		}

		return false, ""
	}

	return true, ""
}

func (h *Handler) setSession(w http.ResponseWriter, token string) {
	http.SetCookie(w, &http.Cookie{
		Name:     SessionCookieName,
		Value:    token,
		Path:     "/",
		MaxAge:   int(SessionTTL / time.Second),
		HttpOnly: true,
		Secure:   h.secureCookies,
		SameSite: http.SameSiteLaxMode,
	})
}

func sessionToken(r *http.Request) string {
	cookie, err := r.Cookie(SessionCookieName)

	if err != nil {
		return ""
	}

	return strings.TrimSpace(cookie.Value)
}
