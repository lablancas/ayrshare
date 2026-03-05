package cmd

import (
	"encoding/json"
	"fmt"

	"github.com/spf13/cobra"
)

var postCmd = &cobra.Command{
	Use:   "post",
	Short: "Publish, get, update, and delete social media posts",
	Long: `Manage social media posts across 13 platforms: Bluesky, Facebook, Google Business
Profile, Instagram, LinkedIn, Pinterest, Reddit, Snapchat, Telegram, TikTok,
X/Twitter, and YouTube.

Create posts immediately or schedule them for the future. Attach images, videos,
and links. Use --body to access the full Ayrshare API for platform-specific options.

POSTING LIMITS (per social network, per 24 hours):
  Bluesky: 50    Facebook: 25 (recommended)  GMB: 15
  Instagram: 30  LinkedIn: 25                Pinterest: 20
  Reddit: 40     Snapchat: 30                Telegram: 25
  Threads: 50    TikTok: 15                  X/Twitter: 50
  YouTube: 10

Exceeding recommended limits may decrease engagement or trigger platform-level
blocking. Ayrshare enforces hard limits set by the networks.

API RATE LIMIT: 300 requests per 5-minute window per User Profile.`,
}

var postCreateCmd = &cobra.Command{
	Use:   "create",
	Short: "Publish a post to social media platforms",
	Long: `Publish a post to linked social media platforms.

Examples:
  ayrshare post create --text "Hello world!" --platforms twitter,linkedin
  ayrshare post create --text "Check this out" --platforms instagram --media-urls "https://example.com/img.jpg"
  ayrshare post create --text "Scheduled post" --platforms facebook --schedule "2026-07-08T12:30:00Z"
  ayrshare post create --body '{"post":"Advanced","platforms":["twitter"],"shortenLinks":true}'`,
	RunE: func(cmd *cobra.Command, args []string) error {
		c := newClient()

		rawBody, _ := cmd.Flags().GetString("body")
		if rawBody != "" {
			var body interface{}
			if err := json.Unmarshal([]byte(rawBody), &body); err != nil {
				return fmt.Errorf("invalid --body JSON: %w", err)
			}
			return handleResult(c.Post("/post", body))
		}

		text, _ := cmd.Flags().GetString("text")
		platforms, _ := cmd.Flags().GetString("platforms")
		mediaURLs, _ := cmd.Flags().GetStringSlice("media-urls")
		scheduleDate, _ := cmd.Flags().GetString("schedule")
		shortenLinks, _ := cmd.Flags().GetBool("shorten-links")
		autoHashtag, _ := cmd.Flags().GetBool("auto-hashtag")
		title, _ := cmd.Flags().GetString("title")
		requiresApproval, _ := cmd.Flags().GetBool("requires-approval")

		if text == "" {
			return fmt.Errorf("--text or --body is required")
		}
		p := parsePlatforms(platforms)
		if len(p) == 0 {
			return fmt.Errorf("--platforms is required (e.g. twitter,facebook,instagram)")
		}

		body := buildMap(
			"post", text,
			"platforms", p,
			"mediaUrls", mediaURLs,
			"scheduleDate", scheduleDate,
			"shortenLinks", shortenLinks,
			"autoHashtag", autoHashtag,
			"title", title,
			"requiresApproval", requiresApproval,
		)

		return handleResult(c.Post("/post", body))
	},
}

var postGetCmd = &cobra.Command{
	Use:   "get <post-id>",
	Short: "Get details for a specific post",
	Long: `Retrieve the status, parameters, and metadata for a post sent via Ayrshare.

The post ID is the Ayrshare Post ID returned when the post was created.

Examples:
  ayrshare post get PmrbzuYh1hdKMc52zC8
  ayrshare post get PmrbzuYh1hdKMc52zC8 --verbose`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		c := newClient()
		return handleResult(c.Get("/post/"+args[0], nil))
	},
}

var postUpdateCmd = &cobra.Command{
	Use:   "update <post-id>",
	Short: "Update a scheduled or published post",
	Long: `Update a post (reschedule, approve, toggle comments, add notes, etc.).

Examples:
  ayrshare post update <id> --schedule "2026-08-01T14:00:00Z"
  ayrshare post update <id> --approve
  ayrshare post update <id> --notes "Reviewed by marketing"
  ayrshare post update <id> --body '{"id":"<id>","disableComments":true}'`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		c := newClient()

		rawBody, _ := cmd.Flags().GetString("body")
		if rawBody != "" {
			var body interface{}
			if err := json.Unmarshal([]byte(rawBody), &body); err != nil {
				return fmt.Errorf("invalid --body JSON: %w", err)
			}
			return handleResult(c.Put("/post", body))
		}

		scheduleDate, _ := cmd.Flags().GetString("schedule")
		approve, _ := cmd.Flags().GetBool("approve")
		notes, _ := cmd.Flags().GetString("notes")
		disableComments, _ := cmd.Flags().GetBool("disable-comments")
		pause, _ := cmd.Flags().GetBool("pause")
		unpause, _ := cmd.Flags().GetBool("unpause")

		body := map[string]interface{}{"id": args[0]}
		if scheduleDate != "" {
			body["scheduleDate"] = scheduleDate
		}
		if approve {
			body["approved"] = true
		}
		if notes != "" {
			body["notes"] = notes
		}
		if disableComments {
			body["disableComments"] = true
		}
		if cmd.Flags().Changed("disable-comments") && !disableComments {
			body["disableComments"] = false
		}
		if pause {
			body["scheduledPause"] = true
		}
		if unpause {
			body["scheduledPause"] = false
		}

		return handleResult(c.Put("/post", body))
	},
}

var postDeleteCmd = &cobra.Command{
	Use:   "delete",
	Short: "Delete one or more posts",
	Long: `Delete posts by ID, bulk IDs, or all scheduled posts.

Examples:
  ayrshare post delete --id <post-id>
  ayrshare post delete --bulk "id1,id2,id3"
  ayrshare post delete --all-scheduled`,
	RunE: func(cmd *cobra.Command, args []string) error {
		c := newClient()

		id, _ := cmd.Flags().GetString("id")
		bulk, _ := cmd.Flags().GetString("bulk")
		allScheduled, _ := cmd.Flags().GetBool("all-scheduled")

		body := map[string]interface{}{}
		if allScheduled {
			body["deleteAllScheduled"] = true
		} else if bulk != "" {
			body["bulk"] = parsePlatforms(bulk)
		} else if id != "" {
			body["id"] = id
		} else {
			return fmt.Errorf("one of --id, --bulk, or --all-scheduled is required")
		}

		return handleResult(c.Delete("/post", body))
	},
}

var postRetryCmd = &cobra.Command{
	Use:   "retry <post-id>",
	Short: "Retry a failed post",
	Long: `Retry publishing a post that failed with a status of "error".

The post can only be retried once. Check the post status afterwards with "post get".
Before retrying, verify the post hasn't already been published — social networks
may report errors even when they successfully processed the post.

Examples:
  ayrshare post retry PmrbzuYh1hdKMc52zC8
  ayrshare post get PmrbzuYh1hdKMc52zC8   # check status after retry`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		c := newClient()
		body := map[string]interface{}{"id": args[0]}
		return handleResult(c.Put("/post/retry", body))
	},
}

var postBulkCmd = &cobra.Command{
	Use:   "bulk",
	Short: "Publish multiple posts in bulk",
	Long: `Send the full bulk post JSON body.

Example:
  ayrshare post bulk --body '[{"post":"First","platforms":["twitter"]},{"post":"Second","platforms":["facebook"]}]'`,
	RunE: func(cmd *cobra.Command, args []string) error {
		c := newClient()
		rawBody, _ := cmd.Flags().GetString("body")
		if rawBody == "" {
			return fmt.Errorf("--body is required (JSON array of post objects)")
		}
		var body interface{}
		if err := json.Unmarshal([]byte(rawBody), &body); err != nil {
			return fmt.Errorf("invalid --body JSON: %w", err)
		}
		return handleResult(c.Post("/post/bulk", body))
	},
}

func init() {
	rootCmd.AddCommand(postCmd)
	postCmd.AddCommand(postCreateCmd, postGetCmd, postUpdateCmd, postDeleteCmd, postRetryCmd, postBulkCmd)

	f := postCreateCmd.Flags()
	f.String("text", "", "Post text content")
	f.String("platforms", "", "Comma-separated platforms (e.g. twitter,facebook,instagram,linkedin)")
	f.StringSlice("media-urls", nil, "Media URLs to attach")
	f.String("schedule", "", "Schedule date in UTC ISO-8601 (e.g. 2026-07-08T12:30:00Z)")
	f.Bool("shorten-links", false, "Shorten links in the post")
	f.Bool("auto-hashtag", false, "Auto-generate hashtags")
	f.String("title", "", "Post title (YouTube, Pinterest)")
	f.Bool("requires-approval", false, "Require approval before publishing")
	f.String("body", "", "Raw JSON body (overrides all other flags)")

	uf := postUpdateCmd.Flags()
	uf.String("schedule", "", "New schedule date (UTC ISO-8601)")
	uf.Bool("approve", false, "Approve a post awaiting approval")
	uf.String("notes", "", "Set notes on the post")
	uf.Bool("disable-comments", false, "Disable comments on the post")
	uf.Bool("pause", false, "Pause a scheduled post")
	uf.Bool("unpause", false, "Unpause a scheduled post")
	uf.String("body", "", "Raw JSON body (overrides all other flags)")

	df := postDeleteCmd.Flags()
	df.String("id", "", "Ayrshare post ID to delete")
	df.String("bulk", "", "Comma-separated post IDs for bulk delete")
	df.Bool("all-scheduled", false, "Delete all pending scheduled posts")

	postBulkCmd.Flags().String("body", "", "JSON array of post objects")

}
