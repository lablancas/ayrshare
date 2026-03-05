// Package api provides an HTTP client for the Ayrshare social media REST API.
//
// All API requests are authenticated via a Bearer token in the Authorization
// header. Business/Enterprise plans can target user profiles by setting the
// Profile-Key header via [WithProfileKey].
//
// The client returns raw JSON responses as [json.RawMessage] along with the
// HTTP status code, leaving response interpretation to the caller.
package api

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// DefaultBaseURL is the production Ayrshare API base URL.
const DefaultBaseURL = "https://api.ayrshare.com/api"

// Client is an HTTP client for the Ayrshare API.
type Client struct {
	BaseURL    string       // API base URL (default: DefaultBaseURL)
	APIKey     string       // Bearer token for authentication
	ProfileKey string       // Optional user profile key (Business/Enterprise)
	HTTP       *http.Client // Underlying HTTP client
	Verbose    bool         // When true, logs request/response info to stderr
}

// Option configures a [Client].
type Option func(*Client)

// WithBaseURL overrides the default API base URL.
func WithBaseURL(u string) Option { return func(c *Client) { c.BaseURL = strings.TrimRight(u, "/") } }

// WithProfileKey sets the Profile-Key header for user profile operations.
func WithProfileKey(k string) Option { return func(c *Client) { c.ProfileKey = k } }

// WithVerbose enables HTTP request/response logging to stderr.
func WithVerbose(v bool) Option { return func(c *Client) { c.Verbose = v } }

// New creates a new Ayrshare API client with the given API key and options.
func New(apiKey string, opts ...Option) *Client {
	c := &Client{
		BaseURL: DefaultBaseURL,
		APIKey:  apiKey,
		HTTP:    &http.Client{Timeout: 60 * time.Second},
	}
	for _, o := range opts {
		o(c)
	}
	return c
}

// APIError is returned when the Ayrshare API responds with a non-2xx status code.
// The Body field contains the full response for inspection.
type APIError struct {
	StatusCode    int
	Status        string
	Body          json.RawMessage
	RateLimitMax  string // x-ratelimit-max header (if present)
	RateLimitUsed string // x-ratelimit-count header (if present)
}

func (e *APIError) Error() string {
	msg := extractErrorMessage(e.Body)
	switch {
	case e.StatusCode == 401:
		return fmt.Sprintf("authentication failed (%d): check your API key and ensure it is valid", e.StatusCode)
	case e.StatusCode == 403:
		if msg != "" {
			return fmt.Sprintf("forbidden (%d): %s", e.StatusCode, msg)
		}
		return fmt.Sprintf("forbidden (%d): you do not have permission for this action", e.StatusCode)
	case e.StatusCode == 429:
		s := fmt.Sprintf("rate limited (%d): too many requests", e.StatusCode)
		if e.RateLimitMax != "" {
			s += fmt.Sprintf(" (used %s of %s per 5-min window)", e.RateLimitUsed, e.RateLimitMax)
		}
		s += ". Wait 5 minutes before retrying."
		return s
	case e.StatusCode == 500:
		if msg != "" {
			return fmt.Sprintf("server error (%d): %s. Retry the request. If it persists, verify the endpoint URL and JSON payload.", e.StatusCode, msg)
		}
		return fmt.Sprintf("server error (%d): internal error. Retry the request.", e.StatusCode)
	case e.StatusCode == 502 || e.StatusCode == 504:
		return fmt.Sprintf("gateway error (%d): the server is temporarily unavailable. Retry the request, and consider using api.ayrshare.com as the base endpoint.", e.StatusCode)
	case msg != "":
		return fmt.Sprintf("api error (%d): %s", e.StatusCode, msg)
	default:
		return fmt.Sprintf("api error (%d): %s", e.StatusCode, e.Status)
	}
}

// Retryable returns true if the error is transient and the request can be retried.
func (e *APIError) Retryable() bool {
	return e.StatusCode == 429 || e.StatusCode >= 500
}

// ExitCode returns a differentiated exit code for agent use:
//
//	2 = authentication/permission error (401, 403)
//	3 = rate limit exceeded (429)
//	4 = client error (400, 404, other 4xx)
//	5 = server error (5xx)
func (e *APIError) ExitCode() int {
	switch {
	case e.StatusCode == 401 || e.StatusCode == 403:
		return 2
	case e.StatusCode == 429:
		return 3
	case e.StatusCode >= 400 && e.StatusCode < 500:
		return 4
	default:
		return 5
	}
}

// extractErrorMessage tries to pull a human-readable message from an Ayrshare error response.
func extractErrorMessage(body json.RawMessage) string {
	var resp struct {
		Message string `json:"message"`
		Errors  []struct {
			Message  string `json:"message"`
			Platform string `json:"platform"`
		} `json:"errors"`
	}
	if json.Unmarshal(body, &resp) != nil {
		return ""
	}
	if resp.Message != "" {
		return resp.Message
	}
	if len(resp.Errors) > 0 && resp.Errors[0].Message != "" {
		msg := resp.Errors[0].Message
		if resp.Errors[0].Platform != "" {
			msg = "[" + resp.Errors[0].Platform + "] " + msg
		}
		if len(resp.Errors) > 1 {
			msg += fmt.Sprintf(" (and %d more errors)", len(resp.Errors)-1)
		}
		return msg
	}
	return ""
}

func (c *Client) do(method, path string, body io.Reader, contentType string, query url.Values) (json.RawMessage, int, error) {
	u := c.BaseURL + path
	if len(query) > 0 {
		u += "?" + query.Encode()
	}

	req, err := http.NewRequest(method, u, body)
	if err != nil {
		return nil, 0, err
	}

	req.Header.Set("Authorization", "Bearer "+c.APIKey)
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	if c.ProfileKey != "" {
		req.Header.Set("Profile-Key", c.ProfileKey)
	}

	if c.Verbose {
		fmt.Fprintf(os.Stderr, "→ %s %s\n", method, u)
	}

	resp, err := c.HTTP.Do(req)
	if err != nil {
		return nil, 0, err
	}
	defer resp.Body.Close()

	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, resp.StatusCode, fmt.Errorf("read response: %w", err)
	}

	if c.Verbose {
		fmt.Fprintf(os.Stderr, "← %d %s\n", resp.StatusCode, resp.Status)
		if rlMax := resp.Header.Get("x-ratelimit-max"); rlMax != "" {
			fmt.Fprintf(os.Stderr, "  Rate-Limit: %s/%s per 5-min window\n",
				resp.Header.Get("x-ratelimit-count"), rlMax)
		}
	}

	if resp.StatusCode >= 400 {
		return json.RawMessage(raw), resp.StatusCode, &APIError{
			StatusCode:    resp.StatusCode,
			Status:        resp.Status,
			Body:          json.RawMessage(raw),
			RateLimitMax:  resp.Header.Get("x-ratelimit-max"),
			RateLimitUsed: resp.Header.Get("x-ratelimit-count"),
		}
	}

	return json.RawMessage(raw), resp.StatusCode, nil
}

// Get sends a GET request with optional query parameters.
func (c *Client) Get(path string, query url.Values) (json.RawMessage, int, error) {
	return c.do("GET", path, nil, "", query)
}

// Post sends a POST request with a JSON-encoded body.
func (c *Client) Post(path string, body interface{}) (json.RawMessage, int, error) {
	return c.jsonRequest("POST", path, body)
}

// Put sends a PUT request with a JSON-encoded body.
func (c *Client) Put(path string, body interface{}) (json.RawMessage, int, error) {
	return c.jsonRequest("PUT", path, body)
}

// Delete sends a DELETE request with a JSON-encoded body.
func (c *Client) Delete(path string, body interface{}) (json.RawMessage, int, error) {
	return c.jsonRequest("DELETE", path, body)
}

// PostRaw sends a POST request with a raw byte body and the specified content type.
// Used for endpoints that expect non-JSON input (e.g. validate/json with text/plain).
func (c *Client) PostRaw(path string, data []byte, contentType string) (json.RawMessage, int, error) {
	return c.do("POST", path, bytes.NewReader(data), contentType, nil)
}

func (c *Client) jsonRequest(method, path string, body interface{}) (json.RawMessage, int, error) {
	var r io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return nil, 0, fmt.Errorf("marshal body: %w", err)
		}
		r = bytes.NewReader(b)
	}
	return c.do(method, path, r, "application/json", nil)
}

// UploadFile sends a multipart form upload. The file at filePath is sent as the
// "file" field. Optional fileName and description are included as form fields.
func (c *Client) UploadFile(path, filePath, fileName, description string) (json.RawMessage, int, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return nil, 0, fmt.Errorf("open file: %w", err)
	}
	defer file.Close()

	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)

	part, err := w.CreateFormFile("file", filepath.Base(filePath))
	if err != nil {
		return nil, 0, err
	}
	if _, err := io.Copy(part, file); err != nil {
		return nil, 0, err
	}
	if fileName != "" {
		_ = w.WriteField("fileName", fileName)
	}
	if description != "" {
		_ = w.WriteField("description", description)
	}
	w.Close()

	return c.do("POST", path, &buf, w.FormDataContentType(), nil)
}
