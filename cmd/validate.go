package cmd

import (
	"encoding/json"
	"fmt"

	"github.com/spf13/cobra"
)

var validateCmd = &cobra.Command{
	Use:   "validate",
	Short: "Validate posts and JSON before publishing",
	Long: `Pre-validate posts before publishing to catch issues early.

Check text length against platform limits, verify media formats, and validate
JSON payloads. Validation uses Ayrshare's internal algorithms — posts may
still be rejected by social networks at publish time.`,
}

var validatePostCmd = &cobra.Command{
	Use:   "post",
	Short: "Validate a post before publishing",
	Long: `Check a post for potential issues before publishing.
Send the same JSON you would send to "post create".

Examples:
  ayrshare validate post --text "Hello!" --platforms twitter,instagram
  ayrshare validate post --body '{"post":"Hello!","platforms":["twitter"]}'`,
	RunE: func(cmd *cobra.Command, args []string) error {
		c := newClient()

		rawBody, _ := cmd.Flags().GetString("body")
		if rawBody != "" {
			var body interface{}
			if err := json.Unmarshal([]byte(rawBody), &body); err != nil {
				return fmt.Errorf("invalid --body JSON: %w", err)
			}
			return handleResult(c.Post("/validate/post", body))
		}

		text, _ := cmd.Flags().GetString("text")
		platforms, _ := cmd.Flags().GetString("platforms")
		mediaURLs, _ := cmd.Flags().GetStringSlice("media-urls")

		if text == "" {
			return fmt.Errorf("--text or --body is required")
		}

		body := buildMap(
			"post", text,
			"platforms", parsePlatforms(platforms),
			"mediaUrls", mediaURLs,
		)

		return handleResult(c.Post("/validate/post", body))
	},
}

var validateJSONCmd = &cobra.Command{
	Use:   "json <json-string>",
	Short: "Validate JSON formatting",
	Long: `Check if a JSON string is valid. Useful for debugging API requests.

Examples:
  ayrshare validate json '{"post": "Hello", "platforms": ["twitter"]}'`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		c := newClient()
		return handleResult(c.PostRaw("/validate/json", []byte(args[0]), "text/plain"))
	},
}

var validateLengthCmd = &cobra.Command{
	Use:   "length",
	Short: "Check post text length against platform limits",
	Long: `Calculate the weighted character count for each platform and check if valid.

Examples:
  ayrshare validate length --text "Hello world!"
  ayrshare validate length --text "Hello world!" --platforms twitter,instagram`,
	RunE: func(cmd *cobra.Command, args []string) error {
		c := newClient()
		text, _ := cmd.Flags().GetString("text")
		platforms, _ := cmd.Flags().GetString("platforms")

		if text == "" {
			return fmt.Errorf("--text is required")
		}

		body := map[string]interface{}{"post": text}
		if p := parsePlatforms(platforms); len(p) > 0 {
			body["platforms"] = p
		}

		return handleResult(c.Post("/validate/postLength", body))
	},
}

var validateSubredditCmd = &cobra.Command{
	Use:   "subreddit <subreddit-name>",
	Short: "Check if a subreddit exists",
	Long: `Verify a subreddit exists before posting to Reddit. Pass the subreddit name without the /r/ prefix.

Examples:
  ayrshare validate subreddit test`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		c := newClient()
		return handleResult(c.Get("/validate/subreddit/"+args[0], nil))
	},
}

func init() {
	rootCmd.AddCommand(validateCmd)
	validateCmd.AddCommand(validatePostCmd, validateJSONCmd, validateLengthCmd, validateSubredditCmd)

	pf := validatePostCmd.Flags()
	pf.String("text", "", "Post text to validate")
	pf.String("platforms", "", "Comma-separated platforms")
	pf.StringSlice("media-urls", nil, "Media URLs to validate")
	pf.String("body", "", "Raw JSON body (overrides other flags)")

	lf := validateLengthCmd.Flags()
	lf.String("text", "", "Post text to check length")
	lf.String("platforms", "", "Comma-separated platforms to check against")
}
