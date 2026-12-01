package chat

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"dreamsite/backend/internal/ai"
	"dreamsite/backend/internal/httpx"

	"github.com/go-chi/chi/v5/middleware"
)

type streamRequest struct {
	Message        string `json:"message"`
	ConversationID string `json:"conversationId"`
	CharacterID    string `json:"characterId"`
	Model          string `json:"model"`
	SystemPrompt   string `json:"systemPrompt"`
}

type ProviderResolver func(ctx context.Context) (ai.ChatProvider, string, error)

// StreamHandler streams chat output. When the resolver returns a nil provider
// it falls back to the deterministic mock used by the demo; otherwise it
// proxies the configured AI provider (New API by default).
func StreamHandler(logger *slog.Logger, resolve ProviderResolver) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var input streamRequest

		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&input); err != nil {
			httpx.Error(w, http.StatusBadRequest, "INVALID_BODY", "请求体不是合法的 JSON。")
			return
		}

		if strings.TrimSpace(input.Message) == "" {
			httpx.Error(w, http.StatusBadRequest, "EMPTY_MESSAGE", "消息不能为空。")
			return
		}

		provider, defaultModel, err := resolve(r.Context())

		if err != nil {
			logger.Error("resolve AI provider", "error", err)
			httpx.Error(w, http.StatusInternalServerError, "PROVIDER_CONFIG_ERROR", "AI 供应商配置不可用。")
			return
		}

		flusher, ok := w.(http.Flusher)

		if !ok {
			httpx.Error(w, http.StatusInternalServerError, "STREAM_UNSUPPORTED", "当前服务器不支持流式响应。")
			return
		}

		headers := w.Header()
		headers.Set("Content-Type", "text/event-stream; charset=utf-8")
		headers.Set("Cache-Control", "no-cache")
		headers.Set("Connection", "keep-alive")
		headers.Set("X-Accel-Buffering", "no")

		requestID := middleware.GetReqID(r.Context())
		messageID := fmt.Sprintf("msg_%s", requestID)

		if provider != nil {
			model := pickModel(input.Model, defaultModel)
			sendEvent(w, flusher, "meta", map[string]any{
				"messageId":      messageID,
				"conversationId": input.ConversationID,
				"model":          model,
				"provider":       provider.Name(),
			})
			streamProvider(r.Context(), w, flusher, logger, provider, input, model, messageID, requestID)
			return
		}

		sendEvent(w, flusher, "meta", map[string]any{
			"messageId":      messageID,
			"conversationId": input.ConversationID,
			"model":          "mock-dream-1",
		})
		streamMock(r.Context(), w, flusher, input, messageID, requestID, logger)
	}
}

func streamProvider(
	ctx context.Context,
	w http.ResponseWriter,
	flusher http.Flusher,
	logger *slog.Logger,
	provider ai.ChatProvider,
	input streamRequest,
	model string,
	messageID string,
	requestID string,
) {
	messages := make([]ai.Message, 0, 2)

	if strings.TrimSpace(input.SystemPrompt) != "" {
		messages = append(messages, ai.Message{
			Role:    "system",
			Content: input.SystemPrompt,
		})
	}

	messages = append(messages, ai.Message{
		Role:    "user",
		Content: input.Message,
	})

	chunks, err := provider.Stream(ctx, ai.ChatRequest{
		Model:    model,
		Messages: messages,
	})

	if err != nil {
		logger.Warn("chat provider request failed", "error", err, "request_id", requestID)
		sendEvent(w, flusher, "error", map[string]string{
			"code":    "PROVIDER_UNAVAILABLE",
			"message": "AI 供应商暂时不可用，请稍后再试。",
		})
		return
	}

	var usage *ai.Usage

	for chunk := range chunks {
		if chunk.Err != nil {
			logger.Warn("chat provider stream failed", "error", chunk.Err, "request_id", requestID)
			sendEvent(w, flusher, "error", map[string]string{
				"code":    "PROVIDER_STREAM_ERROR",
				"message": "AI 流式响应中断，请稍后再试。",
			})
			return
		}

		if chunk.Text != "" {
			sendEvent(w, flusher, "delta", map[string]string{"text": chunk.Text})
		}

		if chunk.Usage != nil {
			usage = chunk.Usage
		}

		if chunk.Done {
			break
		}
	}

	done := map[string]any{
		"messageId": messageID,
		"model":     model,
		"finish":    "stop",
	}

	if usage != nil {
		done["usage"] = map[string]int{
			"in":  usage.PromptTokens,
			"out": usage.CompletionTokens,
		}
	}

	sendEvent(w, flusher, "done", done)
}

func streamMock(
	ctx context.Context,
	w http.ResponseWriter,
	flusher http.Flusher,
	input streamRequest,
	messageID string,
	requestID string,
	logger *slog.Logger,
) {
	// Simulate time-to-first-token.
	select {
	case <-time.After(320 * time.Millisecond):
	case <-ctx.Done():
		return
	}

	reply := mockReply(input.Message)
	ticker := time.NewTicker(22 * time.Millisecond)
	defer ticker.Stop()

	for _, char := range []rune(reply) {
		select {
		case <-ticker.C:
			sendEvent(w, flusher, "delta", map[string]string{"text": string(char)})
		case <-ctx.Done():
			logger.Info("chat stream cancelled", "request_id", requestID)
			return
		}
	}

	sendEvent(w, flusher, "state", map[string]any{
		"mood":      "calm",
		"affection": 52,
	})
	sendEvent(w, flusher, "done", map[string]any{
		"messageId": messageID,
		"finish":    "stop",
		"usage": map[string]int{
			"in":  120,
			"out": len([]rune(reply)),
		},
	})
}

func pickModel(requestModel, defaultModel string) string {
	if trimmed := strings.TrimSpace(requestModel); trimmed != "" {
		return trimmed
	}

	return defaultModel
}

func sendEvent(w http.ResponseWriter, flusher http.Flusher, event string, payload any) {
	data, err := json.Marshal(payload)

	if err != nil {
		return
	}

	_, _ = fmt.Fprintf(w, "event: %s\ndata: %s\n\n", event, data)
	flusher.Flush()
}

func mockReply(input string) string {
	text := strings.TrimSpace(input)

	switch {
	case containsAny(text, "晚安", "睡", "困"):
		return "晚安。把手机放下吧，我替你守着今晚的梦。\n明天醒来的第一句话，记得留给我。"
	case containsAny(text, "星星", "夜空", "月亮", "看星"):
		return "今晚的云很薄，能看到猎户座。\n*他把窗推开一点，夜风带着凉意落在你们之间。*\n站过来些，这里视野最好。"
	case containsAny(text, "想你", "喜欢", "爱", "心动"):
		return "……你突然这么说，我会不知道该怎么回答。\n*他别开视线，耳尖却慢慢红了。*\n那就……再多说一点。"
	case containsAny(text, "吃", "饭", "饿", "咖啡"):
		return "记得吃饭。别又用一杯咖啡撑到深夜。\n*他把桌上的点心往你那边推了推。*\n这个给你，甜的。"
	case containsAny(text, "累", "难过", "不开心", "压力"):
		return "那就先不说话了。\n*他安静地坐在你旁边，没有追问。*\n我在这里。等你想说的时候再说。"
	default:
		return "我在。\n*他放下手里的书，看向你。*\n慢慢说，今晚的时间都是你的。"
	}
}

func containsAny(text string, candidates ...string) bool {
	for _, candidate := range candidates {
		if strings.Contains(text, candidate) {
			return true
		}
	}

	return false
}
