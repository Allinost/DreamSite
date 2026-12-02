package auth

import (
	"context"
	"crypto/subtle"
	"net/http"
	"strings"

	"dreamsite/backend/internal/httpx"
)

type SiteInfo struct {
	Slug   string
	Role   string
	UserID string
}

type siteContextKey struct{}

func WithSite(ctx context.Context, info SiteInfo) context.Context {
	return context.WithValue(ctx, siteContextKey{}, info)
}

func SiteFromContext(ctx context.Context) (SiteInfo, bool) {
	info, ok := ctx.Value(siteContextKey{}).(SiteInfo)

	return info, ok
}

type Middleware struct {
	service     *Service
	adminToken  string
	defaultSite string
}

func NewMiddleware(service *Service, adminToken string, defaultSite string) *Middleware {
	return &Middleware{service: service, adminToken: adminToken, defaultSite: defaultSite}
}

// RequireSite accepts either a platform admin token or a logged-in user session.
// Session users must be a member of the requested site; the site comes from
// X-DS-Site, falling back to the first site they own.
func (m *Middleware) RequireSite(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if m.service == nil {
			httpx.Error(w, http.StatusServiceUnavailable, "AUTH_DISABLED", "登录服务未启用。")
			return
		}

		if m.adminToken != "" && constantTimeEqual(adminTokenFromRequest(r), m.adminToken) {
			slug := strings.TrimSpace(r.Header.Get("X-DS-Site"))

			if slug == "" {
				slug = m.defaultSite
			}

			if slug == "" {
				httpx.Error(w, http.StatusBadRequest, "SITE_REQUIRED", "请指定站点。")
				return
			}

			next.ServeHTTP(w, r.WithContext(WithSite(r.Context(), SiteInfo{Slug: slug, Role: "platform_admin"})))
			return
		}

		token := sessionToken(r)

		if token == "" {
			httpx.Error(w, http.StatusUnauthorized, "NOT_AUTHENTICATED", "请先登录。")
			return
		}

		user, sites, ok, err := m.service.Session(r.Context(), token)

		if err != nil {
			httpx.Error(w, http.StatusInternalServerError, "SESSION_FAILED", "读取会话失败。")
			return
		}

		if !ok {
			httpx.Error(w, http.StatusUnauthorized, "NOT_AUTHENTICATED", "登录已过期，请重新登录。")
			return
		}

		slug := strings.TrimSpace(r.Header.Get("X-DS-Site"))

		if slug == "" && len(sites) > 0 {
			slug = sites[0].Slug
		}

		if slug == "" {
			httpx.Error(w, http.StatusForbidden, "NO_SITE", "这个账号还没有站点。")
			return
		}

		role, found, err := m.service.SiteRole(r.Context(), user.ID, slug)

		if err != nil {
			httpx.Error(w, http.StatusInternalServerError, "SITE_ROLE_FAILED", "读取站点权限失败。")
			return
		}

		if !found {
			httpx.Error(w, http.StatusForbidden, "SITE_FORBIDDEN", "没有这个站点的管理权限。")
			return
		}

		next.ServeHTTP(w, r.WithContext(WithSite(r.Context(), SiteInfo{Slug: slug, Role: role, UserID: user.ID})))
	})
}

func adminTokenFromRequest(r *http.Request) string {
	provided := strings.TrimSpace(r.Header.Get("X-Admin-Token"))

	if provided != "" {
		return provided
	}

	authorization := strings.TrimSpace(r.Header.Get("Authorization"))

	if strings.HasPrefix(strings.ToLower(authorization), "bearer ") {
		return strings.TrimSpace(authorization[7:])
	}

	return ""
}

func constantTimeEqual(left string, right string) bool {
	return subtle.ConstantTimeCompare([]byte(left), []byte(right)) == 1
}
