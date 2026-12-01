package ai

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestComfyUIQueueHistoryAndView(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/prompt":
			var body struct {
				Prompt   map[string]any `json:"prompt"`
				ClientID string         `json:"client_id"`
			}

			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Errorf("decode prompt: %v", err)
				return
			}

			if body.ClientID != "test-client" || body.Prompt == nil {
				t.Errorf("unexpected prompt: %+v", body)
			}

			_, _ = w.Write([]byte(`{"prompt_id":"p1","number":1,"node_errors":{}}`))

		case "/history/p1":
			_, _ = w.Write([]byte(`{
				"p1": {
					"outputs": {
						"9": {
							"images": [
								{"filename":"out.png","subfolder":"demo","type":"output"}
							]
						}
					}
				}
			}`))

		case "/view":
			if r.URL.Query().Get("filename") != "out.png" {
				t.Errorf("unexpected view query: %s", r.URL.RawQuery)
			}

			w.Header().Set("Content-Type", "image/png")
			_, _ = w.Write([]byte("image-bytes"))

		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	client := NewComfyUI(ComfyUIConfig{
		BaseURL:  server.URL,
		ClientID: "test-client",
	})

	promptID, err := client.Queue(context.Background(), map[string]any{"1": map[string]any{"class_type": "Test"}})

	if err != nil {
		t.Fatalf("queue: %v", err)
	}

	if promptID != "p1" {
		t.Fatalf("unexpected prompt id: %q", promptID)
	}

	history, err := client.History(context.Background(), promptID)

	if err != nil {
		t.Fatalf("history: %v", err)
	}

	images := ExtractImages(history, promptID)

	if len(images) != 1 || images[0].Filename != "out.png" || images[0].Subfolder != "demo" {
		t.Fatalf("unexpected images: %+v", images)
	}

	data, contentType, err := client.View(context.Background(), images[0])

	if err != nil {
		t.Fatalf("view: %v", err)
	}

	if string(data) != "image-bytes" || contentType != "image/png" {
		t.Fatalf("unexpected image: %q %q", string(data), contentType)
	}
}

func TestComfyUIQueueError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "workflow invalid", http.StatusBadRequest)
	}))
	defer server.Close()

	client := NewComfyUI(ComfyUIConfig{BaseURL: server.URL})

	_, err := client.Queue(context.Background(), map[string]any{})

	if err == nil || !strings.Contains(err.Error(), "400") {
		t.Fatalf("expected 400 error, got %v", err)
	}
}
