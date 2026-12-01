package ai

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
)

type ComfyUIConfig struct {
	BaseURL    string
	ClientID   string
	HTTPClient *http.Client
}

type ComfyUI struct {
	baseURL    string
	clientID   string
	httpClient *http.Client
}

type OutputImage struct {
	Filename  string
	Subfolder string
	Type      string
}

func NewComfyUI(cfg ComfyUIConfig) *ComfyUI {
	client := cfg.HTTPClient

	if client == nil {
		client = &http.Client{}
	}

	return &ComfyUI{
		baseURL:    cfg.BaseURL,
		clientID:   cfg.ClientID,
		httpClient: client,
	}
}

// Queue sends a workflow and returns the prompt id.
func (c *ComfyUI) Queue(ctx context.Context, workflow map[string]any) (string, error) {
	payload, err := json.Marshal(map[string]any{
		"prompt":    workflow,
		"client_id": c.clientID,
	})

	if err != nil {
		return "", fmt.Errorf("marshal comfyui workflow: %w", err)
	}

	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodPost,
		endpoint(c.baseURL, "/prompt"),
		bytes.NewReader(payload),
	)

	if err != nil {
		return "", fmt.Errorf("build comfyui request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)

	if err != nil {
		return "", fmt.Errorf("queue comfyui workflow: %w", err)
	}

	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		message, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))

		return "", fmt.Errorf("comfyui returned %d: %s", resp.StatusCode, strings.TrimSpace(string(message)))
	}

	var result struct {
		PromptID  string         `json:"prompt_id"`
		NodeError map[string]any `json:"node_errors"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", fmt.Errorf("decode comfyui response: %w", err)
	}

	if result.PromptID == "" {
		return "", fmt.Errorf("comfyui returned an empty prompt id")
	}

	if len(result.NodeError) > 0 {
		return result.PromptID, fmt.Errorf("comfyui workflow has node errors: %v", result.NodeError)
	}

	return result.PromptID, nil
}

// History returns the raw history entry for a prompt.
func (c *ComfyUI) History(ctx context.Context, promptID string) (map[string]any, error) {
	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodGet,
		endpoint(c.baseURL, "/history/"+url.PathEscape(promptID)),
		nil,
	)

	if err != nil {
		return nil, fmt.Errorf("build comfyui history request: %w", err)
	}

	resp, err := c.httpClient.Do(req)

	if err != nil {
		return nil, fmt.Errorf("load comfyui history: %w", err)
	}

	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		message, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))

		return nil, fmt.Errorf("comfyui history returned %d: %s", resp.StatusCode, strings.TrimSpace(string(message)))
	}

	var history map[string]any

	if err := json.NewDecoder(resp.Body).Decode(&history); err != nil {
		return nil, fmt.Errorf("decode comfyui history: %w", err)
	}

	return history, nil
}

// View downloads an output image.
func (c *ComfyUI) View(ctx context.Context, image OutputImage) ([]byte, string, error) {
	query := url.Values{}
	query.Set("filename", image.Filename)
	query.Set("subfolder", image.Subfolder)
	query.Set("type", image.Type)

	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodGet,
		endpoint(c.baseURL, "/view?"+query.Encode()),
		nil,
	)

	if err != nil {
		return nil, "", fmt.Errorf("build comfyui view request: %w", err)
	}

	resp, err := c.httpClient.Do(req)

	if err != nil {
		return nil, "", fmt.Errorf("download comfyui image: %w", err)
	}

	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		message, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))

		return nil, "", fmt.Errorf("comfyui view returned %d: %s", resp.StatusCode, strings.TrimSpace(string(message)))
	}

	data, err := io.ReadAll(resp.Body)

	if err != nil {
		return nil, "", fmt.Errorf("read comfyui image: %w", err)
	}

	return data, resp.Header.Get("Content-Type"), nil
}

// ExtractImages pulls output image descriptors out of a history entry.
func ExtractImages(history map[string]any, promptID string) []OutputImage {
	entry, ok := history[promptID].(map[string]any)

	if !ok {
		return nil
	}

	outputs, ok := entry["outputs"].(map[string]any)

	if !ok {
		return nil
	}

	var images []OutputImage

	for _, rawOutput := range outputs {
		output, ok := rawOutput.(map[string]any)

		if !ok {
			continue
		}

		rawImages, ok := output["images"].([]any)

		if !ok {
			continue
		}

		for _, rawImage := range rawImages {
			image, ok := rawImage.(map[string]any)

			if !ok {
				continue
			}

			filename, _ := image["filename"].(string)
			subfolder, _ := image["subfolder"].(string)
			imageType, _ := image["type"].(string)

			if imageType == "" {
				imageType = "output"
			}

			if filename == "" {
				continue
			}

			images = append(images, OutputImage{
				Filename:  filename,
				Subfolder: subfolder,
				Type:      imageType,
			})
		}
	}

	return images
}
