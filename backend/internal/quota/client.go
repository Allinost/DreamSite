package quota

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const defaultQuotaPerUnit = 500000

type Client struct {
	httpClient *http.Client
	now        func() time.Time
}

func NewClient() *Client {
	return &Client{
		httpClient: &http.Client{Timeout: 10 * time.Second},
		now:        time.Now,
	}
}

type statusPayload struct {
	Data *struct {
		QuotaPerUnit float64 `json:"quota_per_unit"`
		Currency     string  `json:"quota_display_type"`
	} `json:"data"`
	QuotaPerUnit float64 `json:"quota_per_unit"`
	Currency     string  `json:"quota_display_type"`
}

type tokenUsagePayload struct {
	Success bool `json:"success"`
	Data    *struct {
		TotalGranted   int64 `json:"total_granted"`
		TotalUsed      int64 `json:"total_used"`
		TotalAvailable int64 `json:"total_available"`
		UnlimitedQuota bool  `json:"unlimited_quota"`
		ExpiresAt      int64 `json:"expires_at"`
	} `json:"data"`
	Message string `json:"message"`
}

type accountPayload struct {
	Success bool `json:"success"`
	Data    *struct {
		Quota     int64 `json:"quota"`
		UsedQuota int64 `json:"used_quota"`
	} `json:"data"`
	Message string `json:"message"`
}

func (c *Client) Fetch(ctx context.Context, request Request) (Snapshot, error) {
	root, err := rootURL(request.BaseURL)

	if err != nil {
		return Snapshot{}, err
	}

	quotaPerUnit, currency := c.fetchStatus(ctx, root)

	mode := strings.TrimSpace(request.Mode)

	switch mode {
	case "account":
		return c.fetchAccount(ctx, root, request.SystemToken, request.UserID, quotaPerUnit, currency)
	case "key":
		return c.fetchToken(ctx, root, request.APIKey, quotaPerUnit, currency)
	case "", "auto":
		if request.SystemToken != "" && request.UserID != "" {
			snapshot, err := c.fetchAccount(ctx, root, request.SystemToken, request.UserID, quotaPerUnit, currency)

			if err == nil {
				return snapshot, nil
			}
		}

		return c.fetchToken(ctx, root, request.APIKey, quotaPerUnit, currency)
	default:
		return Snapshot{}, fmt.Errorf("unsupported quota mode %q", mode)
	}
}

func (c *Client) fetchStatus(ctx context.Context, root string) (float64, string) {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, root+"/api/status", nil)

	if err != nil {
		return defaultQuotaPerUnit, "USD"
	}

	response, err := c.httpClient.Do(request)

	if err != nil {
		return defaultQuotaPerUnit, "USD"
	}

	defer response.Body.Close()

	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return defaultQuotaPerUnit, "USD"
	}

	var payload statusPayload

	if err := json.NewDecoder(response.Body).Decode(&payload); err != nil {
		return defaultQuotaPerUnit, "USD"
	}

	unit := payload.QuotaPerUnit
	currency := payload.Currency

	if payload.Data != nil {
		if payload.Data.QuotaPerUnit > 0 {
			unit = payload.Data.QuotaPerUnit
		}

		if payload.Data.Currency != "" {
			currency = payload.Data.Currency
		}
	}

	if unit <= 0 {
		unit = defaultQuotaPerUnit
	}

	if currency == "" {
		currency = "USD"
	}

	return unit, currency
}

func (c *Client) fetchToken(
	ctx context.Context,
	root string,
	apiKey string,
	quotaPerUnit float64,
	currency string,
) (Snapshot, error) {
	if strings.TrimSpace(apiKey) == "" {
		return Snapshot{}, fmt.Errorf("AI API key is not configured")
	}

	request, err := http.NewRequestWithContext(ctx, http.MethodGet, root+"/api/usage/token/", nil)

	if err != nil {
		return Snapshot{}, fmt.Errorf("build token quota request: %w", err)
	}

	request.Header.Set("Authorization", "Bearer "+apiKey)
	request.Header.Set("Accept", "application/json")

	response, err := c.httpClient.Do(request)

	if err != nil {
		return Snapshot{}, fmt.Errorf("load token quota: %w", err)
	}

	defer response.Body.Close()

	if response.StatusCode < 200 || response.StatusCode >= 300 {
		message, _ := io.ReadAll(io.LimitReader(response.Body, 2048))

		return Snapshot{}, fmt.Errorf("token quota returned %d: %s", response.StatusCode, strings.TrimSpace(string(message)))
	}

	var payload tokenUsagePayload

	if err := json.NewDecoder(response.Body).Decode(&payload); err != nil {
		return Snapshot{}, fmt.Errorf("decode token quota: %w", err)
	}

	if !payload.Success || payload.Data == nil {
		message := payload.Message

		if message == "" {
			message = "token quota request failed"
		}

		return Snapshot{}, fmt.Errorf("%s", message)
	}

	snapshot := Snapshot{
		Source:       "key",
		RawRemaining: payload.Data.TotalAvailable,
		RawUsed:      payload.Data.TotalUsed,
		RawGranted:   payload.Data.TotalGranted,
		Unlimited:    payload.Data.UnlimitedQuota,
		Currency:     currency,
		QuotaPerUnit: quotaPerUnit,
		CheckedAt:    c.now().UTC(),
	}

	if quotaPerUnit > 0 {
		snapshot.Remaining = float64(snapshot.RawRemaining) / quotaPerUnit
		snapshot.Used = float64(snapshot.RawUsed) / quotaPerUnit
		snapshot.Granted = float64(snapshot.RawGranted) / quotaPerUnit
	}

	if payload.Data.ExpiresAt > 0 {
		expires := time.Unix(payload.Data.ExpiresAt, 0).UTC()
		snapshot.ExpiresAt = &expires
	}

	return snapshot, nil
}

func (c *Client) fetchAccount(
	ctx context.Context,
	root string,
	systemToken string,
	userID string,
	quotaPerUnit float64,
	currency string,
) (Snapshot, error) {
	if strings.TrimSpace(systemToken) == "" || strings.TrimSpace(userID) == "" {
		return Snapshot{}, fmt.Errorf("account balance requires a system token and user ID")
	}

	request, err := http.NewRequestWithContext(ctx, http.MethodGet, root+"/api/user/self", nil)

	if err != nil {
		return Snapshot{}, fmt.Errorf("build account quota request: %w", err)
	}

	request.Header.Set("Authorization", "Bearer "+systemToken)
	request.Header.Set("New-Api-User", userID)
	request.Header.Set("Accept", "application/json")

	response, err := c.httpClient.Do(request)

	if err != nil {
		return Snapshot{}, fmt.Errorf("load account quota: %w", err)
	}

	defer response.Body.Close()

	if response.StatusCode < 200 || response.StatusCode >= 300 {
		message, _ := io.ReadAll(io.LimitReader(response.Body, 2048))

		return Snapshot{}, fmt.Errorf("account quota returned %d: %s", response.StatusCode, strings.TrimSpace(string(message)))
	}

	var payload accountPayload

	if err := json.NewDecoder(response.Body).Decode(&payload); err != nil {
		return Snapshot{}, fmt.Errorf("decode account quota: %w", err)
	}

	if !payload.Success || payload.Data == nil {
		message := payload.Message

		if message == "" {
			message = "account quota request failed"
		}

		return Snapshot{}, fmt.Errorf("%s", message)
	}

	snapshot := Snapshot{
		Source:       "account",
		RawRemaining: payload.Data.Quota,
		RawUsed:      payload.Data.UsedQuota,
		Currency:     currency,
		QuotaPerUnit: quotaPerUnit,
		CheckedAt:    c.now().UTC(),
	}

	if quotaPerUnit > 0 {
		snapshot.Remaining = float64(snapshot.RawRemaining) / quotaPerUnit
		snapshot.Used = float64(snapshot.RawUsed) / quotaPerUnit
		snapshot.Granted = snapshot.Remaining + snapshot.Used
	}

	return snapshot, nil
}

func rootURL(baseURL string) (string, error) {
	parsed, err := url.Parse(strings.TrimSpace(baseURL))

	if err != nil {
		return "", fmt.Errorf("invalid AI base URL: %w", err)
	}

	if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return "", fmt.Errorf("AI base URL must use http or https")
	}

	if parsed.Host == "" {
		return "", fmt.Errorf("AI base URL must include a host")
	}

	parsed.Path = strings.TrimSuffix(strings.TrimRight(parsed.Path, "/"), "/v1")
	parsed.RawQuery = ""
	parsed.Fragment = ""

	return strings.TrimRight(parsed.String(), "/"), nil
}
