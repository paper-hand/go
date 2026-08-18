// Package paperhand is the official Go SDK for Paperhand.
//
// Paperhand provisions ephemeral VMs via a REST API, authenticated with a
// workspace API key. A typical workflow looks like:
//
//	ph := paperhand.NewClient(os.Getenv("PAPERHAND_API_KEY"))
//	vm, _ := ph.VMs.Create(paperhand.Config{VCPU: 4, Memory: "8GB"})
//	defer vm.Destroy()
//
//	test, _ := vm.Exec(paperhand.ExecConfig{Command: "npm test"})
//	fmt.Println(test.Stdout)
//
//	templates, _ := ph.Templates.List()
//
// The SDK is organized by resource, mirroring the other Paperhand SDKs:
// vm.go holds VM provisioning and instance operations, templates.go holds the
// template catalog, routes.go holds the endpoint constants, and this file holds
// the shared client, configuration, error type, and request helper.
package paperhand

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
)

// DefaultBaseURL is the default Paperhand REST API endpoint. Override it with
// WithBaseURL when talking to a non-production environment.
const DefaultBaseURL = "https://api.paperhand.io"

// Version is the semantic version of this SDK.
const Version = "0.1.7"

// Client is the entry point for the Paperhand SDK. Construct one with
// NewClient. It is safe for concurrent use by multiple goroutines.
type Client struct {
	apiKey     string
	baseURL    string
	httpClient *http.Client

	// VMs manages virtual machine instances.
	VMs *VMsService
	// Templates lists the available VM templates.
	Templates *TemplatesService
	// Shelves manages shelves.
	Shelves *ShelvesService
}

// Option configures a Client. Pass options to NewClient.
type Option func(*Client)

// WithBaseURL overrides the API base URL (defaults to DefaultBaseURL).
func WithBaseURL(baseURL string) Option {
	return func(c *Client) {
		c.baseURL = baseURL
	}
}

// WithHTTPClient overrides the underlying *http.Client, letting callers
// customize timeouts, transports, or proxies.
func WithHTTPClient(hc *http.Client) Option {
	return func(c *Client) {
		if hc != nil {
			c.httpClient = hc
		}
	}
}

// NewClient creates a new Paperhand client authenticated with the given API
// key. If apiKey is empty, the PAPERHAND_API_KEY environment variable is used
// as a fallback. API keys are created in the Paperhand dashboard and are
// prefixed with "ph_".
func NewClient(apiKey string, opts ...Option) *Client {
	if apiKey == "" {
		apiKey = os.Getenv("PAPERHAND_API_KEY")
	}

	c := &Client{
		apiKey:     apiKey,
		baseURL:    DefaultBaseURL,
		httpClient: http.DefaultClient,
	}

	for _, opt := range opts {
		opt(c)
	}

	c.VMs = &VMsService{client: c}
	c.Templates = &TemplatesService{client: c}
	c.Shelves = &ShelvesService{client: c}

	return c
}

// Error represents a non-2xx response from the Paperhand API. It implements
// the error interface.
type Error struct {
	// Status is the HTTP status code returned by the API.
	Status int
	// Message is the human-readable error message parsed from the response
	// body's "error" field, when present.
	Message string
}

// Error implements the error interface.
func (e *Error) Error() string {
	if e.Message == "" {
		return fmt.Sprintf("paperhand: request failed with status %d", e.Status)
	}
	return fmt.Sprintf("paperhand: %s (status %d)", e.Message, e.Status)
}

// do performs a POST request to the given API path with a JSON body and
// decodes the JSON response into out (which may be nil). Non-2xx responses are
// returned as *Error.
func (c *Client) do(ctx context.Context, path string, body, out any) error {
	return c.request(ctx, http.MethodPost, path, body, out)
}

// get performs a GET request to the given API path with no body and decodes the
// JSON response into out (which may be nil). It mirrors do's auth header and
// {"error": ...}-based *Error handling. Non-2xx responses are returned as
// *Error.
func (c *Client) get(ctx context.Context, path string, out any) error {
	return c.request(ctx, http.MethodGet, path, nil, out)
}

// patch performs a PATCH request to the given API path with a JSON body and
// decodes the JSON response into out (which may be nil). Mirrors do's auth
// header and {"error": ...}-based *Error handling. Non-2xx responses are
// returned as *Error.
func (c *Client) patch(ctx context.Context, path string, body, out any) error {
	return c.request(ctx, http.MethodPatch, path, body, out)
}

// putSignedURL uploads the raw bytes in data to an absolute storage URL (such
// as a signed R2 PUT URL) with the given Content-Type header. Unlike request,
// it targets an absolute URL rather than an API path and sends no Authorization
// header, since the URL itself carries the signature. Non-2xx responses are
// returned as *Error.
func (c *Client) putSignedURL(ctx context.Context, url, contentType string, data []byte) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodPut, url, bytes.NewReader(data))
	if err != nil {
		return fmt.Errorf("paperhand: build request: %w", err)
	}
	req.Header.Set("Content-Type", contentType)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("paperhand: send request: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("paperhand: read response body: %w", err)
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		apiErr := &Error{Status: resp.StatusCode}
		// Best-effort parse of the {"error": "..."} body.
		var parsed struct {
			Error string `json:"error"`
		}
		if json.Unmarshal(respBody, &parsed) == nil {
			apiErr.Message = parsed.Error
		}
		return apiErr
	}

	return nil
}

// request issues an HTTP request with the given method to the given API path,
// optionally with a JSON body, and decodes the JSON response into out (which
// may be nil). Non-2xx responses are returned as *Error.
func (c *Client) request(ctx context.Context, method, path string, body, out any) error {
	var reqBody io.Reader
	if body != nil {
		buf, err := json.Marshal(body)
		if err != nil {
			return fmt.Errorf("paperhand: marshal request body: %w", err)
		}
		reqBody = bytes.NewReader(buf)
	}

	url := strings.TrimRight(c.baseURL, "/") + path
	req, err := http.NewRequestWithContext(ctx, method, url, reqBody)
	if err != nil {
		return fmt.Errorf("paperhand: build request: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+c.apiKey)
	if reqBody != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("paperhand: send request: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("paperhand: read response body: %w", err)
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		apiErr := &Error{Status: resp.StatusCode}
		// Best-effort parse of the {"error": "..."} body.
		var parsed struct {
			Error string `json:"error"`
		}
		if json.Unmarshal(respBody, &parsed) == nil {
			apiErr.Message = parsed.Error
		}
		return apiErr
	}

	if out != nil && len(respBody) > 0 {
		if err := json.Unmarshal(respBody, out); err != nil {
			return fmt.Errorf("paperhand: decode response body: %w", err)
		}
	}

	return nil
}
