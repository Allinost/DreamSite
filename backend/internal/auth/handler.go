package auth

import (
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"dreamsite/backend/internal/httpx"
)

type Handler struct {
	service       *Service
	secureCookies bool
}

func NewHandler(service *Service, secureCookies bool) *Handler {
	return &Handler{service: service, secureCookies: secureCookies}
}

type authResponse struct {
	Authenticated bool   `json:"authenticated"`
	User          User   `json:"user"`
	Sites         []Site `json:"sites"`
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
	httpx.JSON(w, http.StatusOK, authResponse{Authenticated: true, User: user, Sites: sites})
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
