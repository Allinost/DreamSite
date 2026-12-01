package site

import (
	"net/http"

	"dreamsite/backend/internal/config"
	"dreamsite/backend/internal/httpx"
)

type siteResponse struct {
	Site struct {
		Slug       string `json:"slug"`
		Name       string `json:"name"`
		Tagline    string `json:"tagline"`
		Locale     string `json:"locale"`
		Timezone   string `json:"timezone"`
		Visibility string `json:"visibility"`
	} `json:"site"`
	User struct {
		Role string `json:"role"`
		Name string `json:"name"`
	} `json:"user"`
	Modules  []moduleSummary `json:"modules"`
	Features map[string]bool `json:"features"`
}

type moduleSummary struct {
	ID      string `json:"id"`
	Enabled bool   `json:"enabled"`
	Slot    string `json:"slot"`
}

func Handler(cfg config.Config) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var response siteResponse
		response.Site.Slug = cfg.SiteSlug
		response.Site.Name = "光之间"
		response.Site.Tagline = "PRIVATE DREAM SPACE"
		response.Site.Locale = "zh-CN"
		response.Site.Timezone = "Asia/Shanghai"
		response.Site.Visibility = "unlisted"
		response.User.Role = "owner"
		response.User.Name = "光"
		response.Features = map[string]bool{"demo": true, "analytics": false}
		response.Modules = []moduleSummary{
			{ID: "chat", Enabled: true, Slot: "main"},
			{ID: "social-feed", Enabled: true, Slot: "aside"},
			{ID: "games", Enabled: true, Slot: "main"},
		}

		httpx.JSON(w, http.StatusOK, response)
	}
}

func ConfigHandler(cfg config.Config) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		httpx.JSON(w, http.StatusOK, map[string]any{
			"schemaVersion": 1,
			"site": map[string]any{
				"slug":       cfg.SiteSlug,
				"name":       "光之间",
				"locale":     "zh-CN",
				"timezone":   "Asia/Shanghai",
				"visibility": "unlisted",
			},
			"theme": map[string]any{
				"preset": "sakura-night",
				"mode":   "dark",
			},
			"modules": []map[string]any{
				{"id": "chat", "enabled": true, "slot": "main", "order": 10, "size": "lg"},
				{"id": "social-feed", "enabled": true, "slot": "aside", "order": 20, "size": "md"},
				{"id": "games", "enabled": true, "slot": "main", "order": 30, "size": "md"},
			},
			"features": map[string]bool{
				"demo":      true,
				"analytics": false,
			},
		})
	}
}
