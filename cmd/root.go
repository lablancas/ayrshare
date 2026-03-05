package cmd

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/lablancas/ayrshare/internal/api"
	"github.com/spf13/cobra"
)

var (
	apiKey     string
	profileKey string
	verbose    bool
	outputJSON bool
)

var rootCmd = &cobra.Command{
	Use:   "ayrshare",
	Short: "CLI wrapper for the Ayrshare social media API",
	Long: `ayrshare is a command-line tool for managing social media through the Ayrshare API.

Publish posts, view analytics, manage comments, upload media, and more —
all from your terminal.

Set your API key via --api-key or the AYRSHARE_API_KEY environment variable.

RATE LIMITS:
  Each User Profile allows 300 API requests per 5-minute window.
  Monitor usage via --verbose (shows Rate-Limit headers) or --output-json
  (includes rate_limit in error responses). Exceeding 1,000 rate-limit
  violations (429 errors) within 24 hours will suspend the profile.

EXIT CODES:
  0 = success, 2 = auth error (don't retry), 3 = rate limit (wait 5 min),
  4 = client error (fix request), 5 = server error (retry)`,
}

// Exit codes:
//
//	0 = success
//	1 = general/transport error
//	2 = authentication/permission error (401, 403)
//	3 = rate limit exceeded (429)
//	4 = client error (400, 404, other 4xx)
//	5 = server error (5xx)
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		var apiErr *api.APIError
		if errors.As(err, &apiErr) {
			os.Exit(apiErr.ExitCode())
		}
		os.Exit(1)
	}
}

func init() {
	rootCmd.PersistentFlags().StringVar(&apiKey, "api-key", "", "Ayrshare API key (env: AYRSHARE_API_KEY)")
	rootCmd.PersistentFlags().StringVar(&profileKey, "profile-key", "", "User profile key (env: AYRSHARE_PROFILE_KEY)")
	rootCmd.PersistentFlags().BoolVar(&verbose, "verbose", false, "Show HTTP request/response details")
	rootCmd.PersistentFlags().BoolVar(&outputJSON, "output-json", false, "Wrap output in a machine-readable JSON envelope")
}

func newClient() *api.Client {
	key := firstNonEmpty(apiKey, os.Getenv("AYRSHARE_API_KEY"))
	if key == "" {
		fmt.Fprintln(os.Stderr, "Error: API key required. Use --api-key or set AYRSHARE_API_KEY.")
		os.Exit(1)
	}

	var opts []api.Option
	if pk := firstNonEmpty(profileKey, os.Getenv("AYRSHARE_PROFILE_KEY")); pk != "" {
		opts = append(opts, api.WithProfileKey(pk))
	}
	if verbose {
		opts = append(opts, api.WithVerbose(true))
	}
	return api.New(key, opts...)
}

func printJSON(data json.RawMessage) {
	var out bytes.Buffer
	if err := json.Indent(&out, data, "", "  "); err != nil {
		fmt.Println(string(data))
		return
	}
	fmt.Println(out.String())
}

// resultEnvelope is the structured JSON output for --output-json mode.
type resultEnvelope struct {
	OK         bool             `json:"ok"`
	StatusCode int              `json:"status_code"`
	Data       json.RawMessage  `json:"data,omitempty"`
	Error      string           `json:"error,omitempty"`
	Retryable  bool             `json:"retryable,omitempty"`
	RetryHint  string           `json:"retry_hint,omitempty"`
	RateLimit  *rateLimitInfo   `json:"rate_limit,omitempty"`
}

type rateLimitInfo struct {
	Max  string `json:"max"`
	Used string `json:"used"`
}

func retryHint(code int) string {
	switch {
	case code == 429:
		return "Wait 5 minutes before retrying."
	case code == 500:
		return "Retry the request. Verify the endpoint URL and JSON payload if it persists."
	case code == 502 || code == 504:
		return "Retry the request. Consider using api.ayrshare.com as the base endpoint."
	default:
		return ""
	}
}

// handleResult is the standard response handler for all commands.
//
// In default mode:
//   - Success: pretty-prints the JSON response to stdout.
//   - API error: prints the response body to stdout and a summary to stderr.
//   - Transport error: returns the error for Cobra to display.
//
// In --output-json mode: wraps the response in a structured envelope with
// ok, status_code, data, error, retryable, and retry_hint fields.
func handleResult(data json.RawMessage, code int, err error) error {
	if outputJSON {
		return handleResultJSON(data, code, err)
	}

	if err == nil {
		printJSON(data)
		return nil
	}

	var apiErr *api.APIError
	if errors.As(err, &apiErr) {
		if len(apiErr.Body) > 0 {
			printJSON(apiErr.Body)
		}
		fmt.Fprintln(os.Stderr, "Error:", apiErr.Error())
		return err
	}

	return err
}

func handleResultJSON(data json.RawMessage, code int, err error) error {
	env := resultEnvelope{StatusCode: code}

	if err == nil {
		env.OK = true
		env.Data = data
	} else {
		var apiErr *api.APIError
		if errors.As(err, &apiErr) {
			env.StatusCode = apiErr.StatusCode
			env.Data = apiErr.Body
			env.Error = apiErr.Error()
			env.Retryable = apiErr.Retryable()
			if env.Retryable {
				env.RetryHint = retryHint(apiErr.StatusCode)
			}
			if apiErr.RateLimitMax != "" {
				env.RateLimit = &rateLimitInfo{
					Max:  apiErr.RateLimitMax,
					Used: apiErr.RateLimitUsed,
				}
			}
		} else {
			env.Error = err.Error()
		}
	}

	out, _ := json.MarshalIndent(env, "", "  ")
	fmt.Println(string(out))
	return err
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if strings.TrimSpace(v) != "" {
			return v
		}
	}
	return ""
}

func parsePlatforms(s string) []string {
	if s == "" {
		return nil
	}
	var out []string
	for _, p := range strings.Split(s, ",") {
		if t := strings.TrimSpace(p); t != "" {
			out = append(out, t)
		}
	}
	return out
}

func buildMap(pairs ...interface{}) map[string]interface{} {
	m := make(map[string]interface{})
	for i := 0; i+1 < len(pairs); i += 2 {
		k, ok := pairs[i].(string)
		if !ok {
			continue
		}
		v := pairs[i+1]
		switch val := v.(type) {
		case string:
			if val != "" {
				m[k] = val
			}
		case []string:
			if len(val) > 0 {
				m[k] = val
			}
		case bool:
			if val {
				m[k] = val
			}
		case int:
			if val != 0 {
				m[k] = val
			}
		default:
			if v != nil {
				m[k] = v
			}
		}
	}
	return m
}
