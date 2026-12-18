// Package barion is a client for the Barion payment gateway API.
package barion

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"time"
)

const (
	SandboxURL = "https://api.test.barion.com"
	LiveURL    = "https://api.barion.com"
)

type Client struct {
	baseURL    string
	posKey     string
	httpClient *http.Client
	logger     *slog.Logger
}

type Option func(*Client)

// WithHTTPClient replaces the default HTTP client, which gives up on a
// request after 30 seconds.
func WithHTTPClient(httpClient *http.Client) Option {
	return func(c *Client) { c.httpClient = httpClient }
}

// WithLogger sets the logger used by CallbackHandler. The default is slog.Default.
func WithLogger(logger *slog.Logger) Option {
	return func(c *Client) { c.logger = logger }
}

// New returns a client for the shop identified by posKey. baseURL is
// SandboxURL or LiveURL.
func New(baseURL, posKey string, opts ...Option) *Client {
	c := &Client{
		baseURL:    strings.TrimRight(baseURL, "/"),
		posKey:     posKey,
		httpClient: &http.Client{Timeout: 30 * time.Second},
		logger:     slog.Default(),
	}
	for _, opt := range opts {
		opt(c)
	}
	return c
}

func (c *Client) do(ctx context.Context, method, path string, in, out any) error {
	var body io.Reader
	if in != nil {
		encoded, err := json.Marshal(in)
		if err != nil {
			return err
		}
		body = bytes.NewReader(encoded)
	}
	req, err := http.NewRequestWithContext(ctx, method, c.baseURL+path, body)
	if err != nil {
		return err
	}
	req.Header.Set("x-pos-key", c.posKey)
	if in != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	res, err := c.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer func() { _ = res.Body.Close() }()
	data, err := io.ReadAll(res.Body)
	if err != nil {
		return err
	}

	// Error bodies are not always JSON (the gateway's proxy answers 429 with
	// HTML), so a failed decode here just leaves the error list empty.
	var envelope struct{ Errors []ErrorDetail }
	_ = json.Unmarshal(data, &envelope)
	if res.StatusCode >= 300 || len(envelope.Errors) > 0 {
		return &APIError{StatusCode: res.StatusCode, Errors: envelope.Errors}
	}
	return json.Unmarshal(data, out)
}
