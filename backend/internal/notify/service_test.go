package notify_test

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"dreamsite/backend/internal/notify"
	"dreamsite/backend/internal/quota"
	"dreamsite/backend/internal/secrets"
)

func newService(t *testing.T, smtp notify.SMTPConfig) (*notify.Service, *notify.MemoryStore) {
	t.Helper()

	cipher, err := secrets.NewCipherFromBytes(bytes.Repeat([]byte("n"), 32))

	if err != nil {
		t.Fatalf("new cipher: %v", err)
	}

	store := notify.NewMemoryStore()

	return notify.NewService(store, cipher, smtp, slog.New(slog.NewTextHandler(io.Discard, nil))), store
}

func TestEvaluateSendsWebhookAndHonorsCooldown(t *testing.T) {
	var bodies []string

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		bodies = append(bodies, string(body))
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	service, _ := newService(t, notify.SMTPConfig{})
	ctx := context.Background()

	if _, err := service.Save(ctx, "hikari", notify.SaveInput{
		Enabled:         true,
		LowThreshold:    5,
		CooldownMinutes: 60,
		WebhookURL:      server.URL,
		WebhookFormat:   "generic",
	}); err != nil {
		t.Fatalf("save: %v", err)
	}

	snapshot := quota.Snapshot{
		Source:    "key",
		Remaining: 3,
		Used:      7,
		Currency:  "USD",
		CheckedAt: time.Now().UTC(),
	}

	result, err := service.Evaluate(ctx, "hikari", snapshot)

	if err != nil {
		t.Fatalf("evaluate: %v", err)
	}

	if len(result.Sent) != 1 || result.Sent[0] != "webhook" {
		t.Fatalf("expected webhook sent, got %+v", result)
	}

	if len(bodies) != 1 || !strings.Contains(bodies[0], `"type":"quota.low"`) {
		t.Fatalf("unexpected webhook body: %+v", bodies)
	}

	var payload map[string]any

	if err := json.Unmarshal([]byte(bodies[0]), &payload); err != nil {
		t.Fatalf("decode body: %v", err)
	}

	if payload["remaining"].(float64) != 3 || payload["threshold"].(float64) != 5 {
		t.Fatalf("unexpected payload: %+v", payload)
	}

	again, err := service.Evaluate(ctx, "hikari", snapshot)

	if err != nil {
		t.Fatalf("evaluate again: %v", err)
	}

	if again.Skipped != "cooldown" || len(bodies) != 1 {
		t.Fatalf("cooldown not honored: %+v bodies=%d", again, len(bodies))
	}

	above, err := service.Evaluate(ctx, "hikari", quota.Snapshot{
		Remaining: 6,
		Currency:  "USD",
		CheckedAt: time.Now().UTC(),
	})

	if err != nil {
		t.Fatalf("evaluate above threshold: %v", err)
	}

	if above.Skipped != "above-threshold" {
		t.Fatalf("unexpected above-threshold result: %+v", above)
	}
}

func TestEvaluateDisabledAndNoChannel(t *testing.T) {
	service, _ := newService(t, notify.SMTPConfig{})
	ctx := context.Background()
	snapshot := quota.Snapshot{Remaining: 0, Currency: "USD", CheckedAt: time.Now().UTC()}

	result, err := service.Evaluate(ctx, "hikari", snapshot)

	if err != nil {
		t.Fatalf("evaluate: %v", err)
	}

	if result.Skipped != "disabled" {
		t.Fatalf("expected disabled, got %+v", result)
	}

	if _, err := service.Save(ctx, "hikari", notify.SaveInput{
		Enabled:         true,
		LowThreshold:    5,
		CooldownMinutes: 60,
		WebhookFormat:   "generic",
	}); err != nil {
		t.Fatalf("save: %v", err)
	}

	result, err = service.Evaluate(ctx, "hikari", snapshot)

	if err != nil {
		t.Fatalf("evaluate no channel: %v", err)
	}

	if result.Skipped != "no-channel" {
		t.Fatalf("expected no-channel, got %+v", result)
	}
}

func TestSavePublicAndWebhookClear(t *testing.T) {
	service, _ := newService(t, notify.SMTPConfig{})
	ctx := context.Background()

	public, err := service.Save(ctx, "hikari", notify.SaveInput{
		Enabled:         true,
		LowThreshold:    2.5,
		CooldownMinutes: 30,
		WebhookURL:      "https://example.com/hooks/abc",
		WebhookFormat:   "wecom",
		EmailRecipients: []string{"owner@example.com", "owner@example.com", "second@example.com"},
	})

	if err != nil {
		t.Fatalf("save: %v", err)
	}

	if !public.HasWebhook || public.WebhookLast4 != "/abc" || public.WebhookFormat != "wecom" {
		t.Fatalf("unexpected public settings: %+v", public)
	}

	if len(public.EmailRecipients) != 2 {
		t.Fatalf("recipients should be deduplicated: %+v", public.EmailRecipients)
	}

	cleared, err := service.Save(ctx, "hikari", notify.SaveInput{
		Enabled:         true,
		LowThreshold:    2.5,
		CooldownMinutes: 30,
		ClearWebhook:    true,
	})

	if err != nil {
		t.Fatalf("clear webhook: %v", err)
	}

	if cleared.HasWebhook {
		t.Fatalf("webhook should be cleared: %+v", cleared)
	}
}
