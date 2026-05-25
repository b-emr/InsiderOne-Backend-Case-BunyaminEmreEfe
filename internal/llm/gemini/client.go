package gemini

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/b-emr/InsiderOne-Backend-Case-BunyaminEmreEfe/internal/config"
	"github.com/b-emr/InsiderOne-Backend-Case-BunyaminEmreEfe/internal/llm"
)

const (
	defaultBaseURL    = "https://generativelanguage.googleapis.com/v1beta"
	maxErrorBodyBytes = 4096
	apiKeyHeader      = "x-goog-api-key"
)

// Client calls the Gemini generateContent REST API.
type Client struct {
	model       string
	apiKey      string
	generateURL string
	httpClient  *http.Client
}

// Option configures a Gemini client (used in tests).
type Option func(*Client)

// WithHTTPClient overrides the HTTP client (timeouts, transport).
func WithHTTPClient(c *http.Client) Option {
	return func(client *Client) {
		if c != nil {
			client.httpClient = c
		}
	}
}

// WithGenerateURL overrides the generateContent endpoint (httptest).
func WithGenerateURL(rawURL string) Option {
	return func(client *Client) {
		if rawURL != "" {
			client.generateURL = rawURL
		}
	}
}

// NewClient builds a Gemini client from application configuration.
func NewClient(cfg config.LLMConfig, opts ...Option) (*Client, error) {
	apiKey := strings.TrimSpace(cfg.APIKey)
	if apiKey == "" {
		return nil, llm.ErrMissingAPIKey
	}

	model := strings.TrimSpace(cfg.Model)
	if model == "" {
		return nil, fmt.Errorf("LLM_MODEL is required when LLM_ENABLED=true")
	}

	timeout := time.Duration(cfg.TimeoutSeconds) * time.Second
	if timeout <= 0 {
		timeout = 20 * time.Second
	}

	client := &Client{
		model:       model,
		apiKey:      apiKey,
		generateURL: generateContentURL(defaultBaseURL, model),
		httpClient: &http.Client{
			Timeout: timeout,
		},
	}

	for _, opt := range opts {
		opt(client)
	}

	return client, nil
}

// Complete sends a built prompt to Gemini and returns the model answer.
func (c *Client) Complete(ctx context.Context, req llm.Request) (llm.Response, error) {
	prompt := req.BuiltPrompt
	if strings.TrimSpace(prompt.UserMessage) == "" {
		return llm.Response{}, llm.ErrEmptyUserMessage
	}

	body, err := json.Marshal(buildGenerateRequest(prompt))
	if err != nil {
		return llm.Response{}, fmt.Errorf("%w: %v", llm.ErrMalformedResponse, err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, c.generateURL, bytes.NewReader(body))
	if err != nil {
		return llm.Response{}, fmt.Errorf("build gemini request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set(apiKeyHeader, c.apiKey)

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) || isTimeout(err) {
			return llm.Response{}, llm.ErrTimeout
		}
		return llm.Response{}, fmt.Errorf("gemini request: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return llm.Response{}, fmt.Errorf("%w: read response body: %v", llm.ErrMalformedResponse, err)
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return llm.Response{}, providerHTTPError(resp.StatusCode, respBody)
	}

	answer, err := parseAnswer(respBody)
	if err != nil {
		return llm.Response{}, err
	}
	if strings.TrimSpace(answer) == "" {
		return llm.Response{}, llm.ErrEmptyAnswer
	}

	return llm.Response{
		Answer: answer,
		Model:  c.model,
	}, nil
}

func buildGenerateRequest(prompt llm.BuiltPrompt) generateContentRequest {
	return generateContentRequest{
		SystemInstruction: &content{
			Parts: []part{{Text: prompt.SystemInstruction}},
		},
		Contents: []content{
			{
				Role:  "user",
				Parts: []part{{Text: prompt.UserPromptBlock()}},
			},
		},
	}
}

func parseAnswer(body []byte) (string, error) {
	var parsed generateContentResponse
	if err := json.Unmarshal(body, &parsed); err != nil {
		return "", llm.ErrMalformedResponse
	}

	for _, candidate := range parsed.Candidates {
		for _, p := range candidate.Content.Parts {
			if text := strings.TrimSpace(p.Text); text != "" {
				return text, nil
			}
		}
	}
	return "", llm.ErrEmptyAnswer
}

func providerHTTPError(status int, body []byte) error {
	if len(body) > maxErrorBodyBytes {
		body = body[:maxErrorBodyBytes]
	}
	msg := strings.TrimSpace(string(body))
	if msg != "" {
		var apiErr geminiAPIError
		if json.Unmarshal(body, &apiErr) == nil && apiErr.Error.Message != "" {
			msg = apiErr.Error.Message
		}
	}
	if msg == "" {
		return fmt.Errorf("%w (HTTP %d)", llm.ErrProviderHTTP, status)
	}
	return fmt.Errorf("%w (HTTP %d): %s", llm.ErrProviderHTTP, status, msg)
}

func isTimeout(err error) bool {
	var netErr net.Error
	return errors.As(err, &netErr) && netErr.Timeout()
}

func generateContentURL(baseURL, model string) string {
	base := strings.TrimRight(baseURL, "/")
	return fmt.Sprintf("%s/models/%s:generateContent", base, url.PathEscape(model))
}

type generateContentRequest struct {
	SystemInstruction *content  `json:"systemInstruction,omitempty"`
	Contents          []content `json:"contents"`
}

type content struct {
	Role  string `json:"role,omitempty"`
	Parts []part `json:"parts"`
}

type part struct {
	Text string `json:"text"`
}

type generateContentResponse struct {
	Candidates []struct {
		Content struct {
			Parts []part `json:"parts"`
		} `json:"content"`
	} `json:"candidates"`
}

type geminiAPIError struct {
	Error struct {
		Message string `json:"message"`
		Status  string `json:"status"`
	} `json:"error"`
}
