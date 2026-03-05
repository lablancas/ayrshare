package api

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// captured is what the test server recorded from an incoming request.
type captured struct {
	Method      string
	Path        string
	Query       string
	ContentType string
	Auth        string
	ProfileKey  string
	Body        string
}

// newTestServer returns an httptest.Server that records each request and
// echoes back a JSON object with {"ok":true}.
func newTestServer(t *testing.T, cap *captured) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cap.Method = r.Method
		cap.Path = r.URL.Path
		cap.Query = r.URL.RawQuery
		cap.ContentType = r.Header.Get("Content-Type")
		cap.Auth = r.Header.Get("Authorization")
		cap.ProfileKey = r.Header.Get("Profile-Key")

		if r.Body != nil {
			b, _ := io.ReadAll(r.Body)
			cap.Body = string(b)
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))
}

func TestNew_Defaults(t *testing.T) {
	c := New("test-key")
	if c.BaseURL != DefaultBaseURL {
		t.Errorf("BaseURL = %q, want %q", c.BaseURL, DefaultBaseURL)
	}
	if c.APIKey != "test-key" {
		t.Errorf("APIKey = %q, want %q", c.APIKey, "test-key")
	}
	if c.ProfileKey != "" {
		t.Errorf("ProfileKey = %q, want empty", c.ProfileKey)
	}
	if c.Verbose {
		t.Error("Verbose should be false by default")
	}
}

func TestNew_WithOptions(t *testing.T) {
	c := New("k",
		WithBaseURL("https://custom.api.com/v1/"),
		WithProfileKey("pk-123"),
		WithVerbose(true),
	)
	if c.BaseURL != "https://custom.api.com/v1" {
		t.Errorf("BaseURL = %q, want trailing slash stripped", c.BaseURL)
	}
	if c.ProfileKey != "pk-123" {
		t.Errorf("ProfileKey = %q", c.ProfileKey)
	}
	if !c.Verbose {
		t.Error("Verbose should be true")
	}
}

func TestGet_SendsCorrectRequest(t *testing.T) {
	var cap captured
	srv := newTestServer(t, &cap)
	defer srv.Close()

	c := New("my-api-key", WithBaseURL(srv.URL))
	q := url.Values{"limit": {"10"}, "status": {"success"}}

	data, code, err := c.Get("/history", q)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if code != 200 {
		t.Errorf("status = %d, want 200", code)
	}

	if cap.Method != "GET" {
		t.Errorf("method = %q, want GET", cap.Method)
	}
	if cap.Path != "/history" {
		t.Errorf("path = %q, want /history", cap.Path)
	}
	if !strings.Contains(cap.Query, "limit=10") {
		t.Errorf("query = %q, missing limit=10", cap.Query)
	}
	if cap.Auth != "Bearer my-api-key" {
		t.Errorf("auth = %q, want Bearer my-api-key", cap.Auth)
	}
	if cap.ContentType != "" {
		t.Errorf("GET should not set Content-Type, got %q", cap.ContentType)
	}

	var resp map[string]bool
	if err := json.Unmarshal(data, &resp); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if !resp["ok"] {
		t.Error("expected ok:true in response")
	}
}

func TestGet_NilQuery(t *testing.T) {
	var cap captured
	srv := newTestServer(t, &cap)
	defer srv.Close()

	c := New("k", WithBaseURL(srv.URL))
	_, _, err := c.Get("/user", nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cap.Query != "" {
		t.Errorf("query = %q, want empty", cap.Query)
	}
}

func TestPost_SendsJSONBody(t *testing.T) {
	var cap captured
	srv := newTestServer(t, &cap)
	defer srv.Close()

	c := New("k", WithBaseURL(srv.URL))
	body := map[string]interface{}{
		"post":      "Hello world",
		"platforms": []string{"twitter", "facebook"},
	}

	_, code, err := c.Post("/post", body)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if code != 200 {
		t.Errorf("status = %d", code)
	}
	if cap.Method != "POST" {
		t.Errorf("method = %q, want POST", cap.Method)
	}
	if cap.ContentType != "application/json" {
		t.Errorf("content-type = %q, want application/json", cap.ContentType)
	}

	var sent map[string]interface{}
	if err := json.Unmarshal([]byte(cap.Body), &sent); err != nil {
		t.Fatalf("unmarshal sent body: %v", err)
	}
	if sent["post"] != "Hello world" {
		t.Errorf("sent post = %v", sent["post"])
	}
}

func TestPut_SendsJSONBody(t *testing.T) {
	var cap captured
	srv := newTestServer(t, &cap)
	defer srv.Close()

	c := New("k", WithBaseURL(srv.URL))
	_, _, err := c.Put("/post", map[string]interface{}{"id": "abc", "notes": "test"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cap.Method != "PUT" {
		t.Errorf("method = %q, want PUT", cap.Method)
	}
	if !strings.Contains(cap.Body, `"id":"abc"`) {
		t.Errorf("body = %q, missing id", cap.Body)
	}
}

func TestDelete_SendsJSONBody(t *testing.T) {
	var cap captured
	srv := newTestServer(t, &cap)
	defer srv.Close()

	c := New("k", WithBaseURL(srv.URL))
	_, _, err := c.Delete("/post", map[string]interface{}{"id": "xyz"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cap.Method != "DELETE" {
		t.Errorf("method = %q, want DELETE", cap.Method)
	}
	if cap.ContentType != "application/json" {
		t.Errorf("content-type = %q", cap.ContentType)
	}
}

func TestPost_NilBody(t *testing.T) {
	var cap captured
	srv := newTestServer(t, &cap)
	defer srv.Close()

	c := New("k", WithBaseURL(srv.URL))
	_, _, err := c.Post("/endpoint", nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cap.Body != "" {
		t.Errorf("body should be empty for nil, got %q", cap.Body)
	}
}

func TestPostRaw_SendsRawContentType(t *testing.T) {
	var cap captured
	srv := newTestServer(t, &cap)
	defer srv.Close()

	c := New("k", WithBaseURL(srv.URL))
	_, _, err := c.PostRaw("/validate/json", []byte(`{"test":true}`), "text/plain")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cap.ContentType != "text/plain" {
		t.Errorf("content-type = %q, want text/plain", cap.ContentType)
	}
	if cap.Body != `{"test":true}` {
		t.Errorf("body = %q", cap.Body)
	}
}

func TestProfileKey_SentInHeader(t *testing.T) {
	var cap captured
	srv := newTestServer(t, &cap)
	defer srv.Close()

	c := New("k", WithBaseURL(srv.URL), WithProfileKey("pk-abc"))
	_, _, err := c.Get("/user", nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cap.ProfileKey != "pk-abc" {
		t.Errorf("Profile-Key = %q, want pk-abc", cap.ProfileKey)
	}
}

func TestProfileKey_OmittedWhenEmpty(t *testing.T) {
	var cap captured
	srv := newTestServer(t, &cap)
	defer srv.Close()

	c := New("k", WithBaseURL(srv.URL))
	_, _, err := c.Get("/user", nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cap.ProfileKey != "" {
		t.Errorf("Profile-Key should be empty, got %q", cap.ProfileKey)
	}
}

func TestUploadFile(t *testing.T) {
	var cap captured
	srv := newTestServer(t, &cap)
	defer srv.Close()

	tmp := filepath.Join(t.TempDir(), "test.png")
	if err := os.WriteFile(tmp, []byte("fake-image-data"), 0644); err != nil {
		t.Fatal(err)
	}

	c := New("k", WithBaseURL(srv.URL))
	_, _, err := c.UploadFile("/media/upload", tmp, "renamed.png", "a test image")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cap.Method != "POST" {
		t.Errorf("method = %q, want POST", cap.Method)
	}
	if !strings.HasPrefix(cap.ContentType, "multipart/form-data") {
		t.Errorf("content-type = %q, want multipart/form-data", cap.ContentType)
	}
	if !strings.Contains(cap.Body, "fake-image-data") {
		t.Error("body should contain the file content")
	}
	if !strings.Contains(cap.Body, "renamed.png") {
		t.Error("body should contain the fileName field")
	}
	if !strings.Contains(cap.Body, "a test image") {
		t.Error("body should contain the description field")
	}
}

func TestUploadFile_NotFound(t *testing.T) {
	c := New("k", WithBaseURL("http://localhost:1"))
	_, _, err := c.UploadFile("/media/upload", "/nonexistent/file.png", "", "")
	if err == nil {
		t.Fatal("expected error for missing file")
	}
}

func TestHTTPError_ReturnsAPIError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte(`{"status":"error","message":"invalid api key"}`))
	}))
	defer srv.Close()

	c := New("bad-key", WithBaseURL(srv.URL))
	data, code, err := c.Get("/user", nil)

	if err == nil {
		t.Fatal("expected error for 401 response")
	}
	if code != 401 {
		t.Errorf("status = %d, want 401", code)
	}
	if !strings.Contains(string(data), "invalid api key") {
		t.Errorf("response body should still be returned, got %s", string(data))
	}

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %T: %v", err, err)
	}
	if apiErr.StatusCode != 401 {
		t.Errorf("APIError.StatusCode = %d, want 401", apiErr.StatusCode)
	}
	if !strings.Contains(apiErr.Error(), "authentication failed") {
		t.Errorf("APIError.Error() = %q, want authentication message", apiErr.Error())
	}
}

func TestAPIError_400_ExtractsMessage(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`{"status":"error","message":"Missing required parameter: platforms"}`))
	}))
	defer srv.Close()

	c := New("k", WithBaseURL(srv.URL))
	_, _, err := c.Post("/post", map[string]interface{}{"post": "hello"})

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %T: %v", err, err)
	}
	if apiErr.StatusCode != 400 {
		t.Errorf("StatusCode = %d, want 400", apiErr.StatusCode)
	}
	if !strings.Contains(apiErr.Error(), "Missing required parameter: platforms") {
		t.Errorf("Error() = %q, want extracted message", apiErr.Error())
	}
}

func TestAPIError_PlatformErrors(t *testing.T) {
	body := `{"status":"error","errors":[
		{"action":"post","status":"error","code":138,"message":"Instagram Error: wrong aspect ratio","platform":"instagram"},
		{"action":"post","status":"error","code":200,"message":"Twitter Error: duplicate","platform":"twitter"}
	]}`
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(body))
	}))
	defer srv.Close()

	c := New("k", WithBaseURL(srv.URL))
	_, _, err := c.Post("/post", nil)

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %T", err)
	}
	errMsg := apiErr.Error()
	if !strings.Contains(errMsg, "[instagram]") {
		t.Errorf("Error() = %q, want platform prefix", errMsg)
	}
	if !strings.Contains(errMsg, "Instagram Error: wrong aspect ratio") {
		t.Errorf("Error() = %q, want first error message", errMsg)
	}
	if !strings.Contains(errMsg, "1 more errors") {
		t.Errorf("Error() = %q, want 'and N more errors'", errMsg)
	}
}

func TestAPIError_429_RateLimit(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("x-ratelimit-max", "300")
		w.Header().Set("x-ratelimit-count", "300")
		w.WriteHeader(http.StatusTooManyRequests)
		_, _ = w.Write([]byte(`{"status":"error","message":"rate limit exceeded"}`))
	}))
	defer srv.Close()

	c := New("k", WithBaseURL(srv.URL))
	_, _, err := c.Get("/post", nil)

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %T", err)
	}
	if apiErr.StatusCode != 429 {
		t.Errorf("StatusCode = %d, want 429", apiErr.StatusCode)
	}
	if apiErr.RateLimitMax != "300" {
		t.Errorf("RateLimitMax = %q, want 300", apiErr.RateLimitMax)
	}
	if apiErr.RateLimitUsed != "300" {
		t.Errorf("RateLimitUsed = %q, want 300", apiErr.RateLimitUsed)
	}
	errMsg := apiErr.Error()
	if !strings.Contains(errMsg, "rate limited") {
		t.Errorf("Error() = %q, want rate limit message", errMsg)
	}
	if !strings.Contains(errMsg, "300") {
		t.Errorf("Error() = %q, want rate limit counts", errMsg)
	}
}

func TestAPIError_500_ServerError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = w.Write([]byte(`{"status":"error","message":"Internal Error"}`))
	}))
	defer srv.Close()

	c := New("k", WithBaseURL(srv.URL))
	_, _, err := c.Get("/post", nil)

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %T", err)
	}
	if apiErr.StatusCode != 500 {
		t.Errorf("StatusCode = %d, want 500", apiErr.StatusCode)
	}
	if !strings.Contains(apiErr.Error(), "Internal Error") {
		t.Errorf("Error() = %q, want extracted message", apiErr.Error())
	}
}

func TestAPIError_BodyStillReturned(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusForbidden)
		_, _ = w.Write([]byte(`{"status":"error","code":403,"message":"forbidden"}`))
	}))
	defer srv.Close()

	c := New("k", WithBaseURL(srv.URL))
	data, code, err := c.Get("/user", nil)
	if err == nil {
		t.Fatal("expected error for 403")
	}
	if code != 403 {
		t.Errorf("status = %d, want 403", code)
	}
	if len(data) == 0 {
		t.Error("response body should be returned even on error")
	}
	if !strings.Contains(string(data), "forbidden") {
		t.Errorf("body = %s, want error details", string(data))
	}
}

func TestAPIError_NonJSONBody(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		w.WriteHeader(http.StatusBadGateway)
		_, _ = w.Write([]byte(`<html><body>Bad Gateway</body></html>`))
	}))
	defer srv.Close()

	c := New("k", WithBaseURL(srv.URL))
	_, _, err := c.Get("/post", nil)

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %T", err)
	}
	if apiErr.StatusCode != 502 {
		t.Errorf("StatusCode = %d, want 502", apiErr.StatusCode)
	}
	if !strings.Contains(apiErr.Error(), "502") {
		t.Errorf("Error() = %q, should include status code", apiErr.Error())
	}
}

func Test2xxSuccess_NoError(t *testing.T) {
	for _, code := range []int{200, 201, 204} {
		t.Run(http.StatusText(code), func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(code)
				_, _ = w.Write([]byte(`{"ok":true}`))
			}))
			defer srv.Close()

			c := New("k", WithBaseURL(srv.URL))
			_, _, err := c.Get("/test", nil)
			if err != nil {
				t.Errorf("unexpected error for %d: %v", code, err)
			}
		})
	}
}

func TestConnectionRefused(t *testing.T) {
	c := New("k", WithBaseURL("http://127.0.0.1:1"))
	_, _, err := c.Get("/anything", nil)
	if err == nil {
		t.Fatal("expected connection error")
	}
}

func TestAPIError_Retryable(t *testing.T) {
	tests := []struct {
		code      int
		retryable bool
	}{
		{400, false},
		{401, false},
		{403, false},
		{404, false},
		{429, true},
		{500, true},
		{502, true},
		{504, true},
	}
	for _, tt := range tests {
		e := &APIError{StatusCode: tt.code, Status: http.StatusText(tt.code), Body: []byte(`{}`)}
		if got := e.Retryable(); got != tt.retryable {
			t.Errorf("Retryable() for %d = %v, want %v", tt.code, got, tt.retryable)
		}
	}
}

func TestAPIError_ExitCode(t *testing.T) {
	tests := []struct {
		code     int
		exitCode int
	}{
		{401, 2},
		{403, 2},
		{400, 4},
		{404, 4},
		{422, 4},
		{429, 3},
		{500, 5},
		{502, 5},
		{504, 5},
	}
	for _, tt := range tests {
		e := &APIError{StatusCode: tt.code, Status: http.StatusText(tt.code), Body: []byte(`{}`)}
		if got := e.ExitCode(); got != tt.exitCode {
			t.Errorf("ExitCode() for %d = %d, want %d", tt.code, got, tt.exitCode)
		}
	}
}

func TestAPIError_RetryGuidance(t *testing.T) {
	tests := []struct {
		code    int
		contain string
	}{
		{429, "Wait 5 minutes"},
		{500, "Retry the request"},
		{502, "Retry the request"},
		{504, "Retry the request"},
		{401, "check your API key"},
		{403, "permission"},
	}
	for _, tt := range tests {
		e := &APIError{StatusCode: tt.code, Status: http.StatusText(tt.code), Body: []byte(`{}`)}
		if !strings.Contains(e.Error(), tt.contain) {
			t.Errorf("Error() for %d = %q, want to contain %q", tt.code, e.Error(), tt.contain)
		}
	}
}

func TestVerbose_ShowsRateLimitHeaders(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("x-ratelimit-max", "300")
		w.Header().Set("x-ratelimit-count", "42")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))
	defer srv.Close()

	c := New("k", WithBaseURL(srv.URL), WithVerbose(true))

	oldStderr := os.Stderr
	r, w, _ := os.Pipe()
	os.Stderr = w

	_, _, err := c.Get("/test", nil)
	if err != nil {
		t.Fatal(err)
	}

	w.Close()
	os.Stderr = oldStderr

	out, _ := io.ReadAll(r)
	output := string(out)
	if !strings.Contains(output, "42/300") {
		t.Errorf("verbose output = %q, want rate limit info", output)
	}
}
