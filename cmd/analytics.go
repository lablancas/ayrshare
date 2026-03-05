package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

var analyticsCmd = &cobra.Command{
	Use:   "analytics",
	Short: "Get analytics for posts and social accounts",
	Long: `Get real-time analytics data including likes, impressions, views, shares,
followers, and demographics.

Three types of analytics are available:
  - Post analytics: metrics for a specific post
  - Social analytics: account-level metrics for a social network
  - Link analytics: click data for shortened links

RATE LIMITS:
  Standard API limit: 300 requests per 5-minute window per User Profile.
  X/Twitter analytics have additional daily limits:
    - Business plans: 1,000 requests per 24 hours
    - Premium plans: 500 requests per 24 hours
  X/Twitter monthly limits (reset on 2nd of each month at 00:00 UTC):
    - Business plans: 100,000 requests per month
    - Premium plans: 5,000 requests per month`,
}

var analyticsPostCmd = &cobra.Command{
	Use:   "post <post-id>",
	Short: "Get analytics for a specific post",
	Long: `Get real-time analytics (likes, views, impressions) for a post sent via Ayrshare.

Examples:
  ayrshare analytics post <ayrshare-post-id>
  ayrshare analytics post <ayrshare-post-id> --platforms twitter,instagram`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		c := newClient()
		platforms, _ := cmd.Flags().GetString("platforms")

		body := map[string]interface{}{"id": args[0]}
		if p := parsePlatforms(platforms); len(p) > 0 {
			body["platforms"] = p
		}

		return handleResult(c.Post("/analytics/post", body))
	},
}

var analyticsSocialCmd = &cobra.Command{
	Use:   "social <platform>",
	Short: "Get analytics for a social account",
	Long: `Get account-level analytics (followers, impressions, demographics).

Platforms: bluesky, facebook, gmb, instagram, linkedin, pinterest, reddit, snapchat, threads, tiktok, twitter, youtube

Examples:
  ayrshare analytics social instagram
  ayrshare analytics social facebook`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		c := newClient()
		body := map[string]interface{}{"platforms": []string{args[0]}}
		return handleResult(c.Post("/analytics/social", body))
	},
}

var analyticsSocialByIDCmd = &cobra.Command{
	Use:   "social-by-id",
	Short: "Get analytics for a post by its social platform ID",
	Long: `Get analytics using the native social platform post ID (for posts not sent via Ayrshare).

Examples:
  ayrshare analytics social-by-id --id <social-post-id> --platform twitter
  ayrshare analytics social-by-id --ids "id1,id2,id3" --platform instagram`,
	RunE: func(cmd *cobra.Command, args []string) error {
		c := newClient()

		id, _ := cmd.Flags().GetString("id")
		ids, _ := cmd.Flags().GetString("ids")
		platform, _ := cmd.Flags().GetString("platform")

		if platform == "" {
			return fmt.Errorf("--platform is required")
		}

		body := map[string]interface{}{
			"platforms":        []string{platform},
			"searchPlatformId": true,
		}
		if ids != "" {
			body["postIds"] = parsePlatforms(ids)
		} else if id != "" {
			body["id"] = id
		} else {
			return fmt.Errorf("--id or --ids is required")
		}

		return handleResult(c.Post("/analytics/post", body))
	},
}

var analyticsLinkCmd = &cobra.Command{
	Use:   "link [link-id]",
	Short: "Get analytics for shortened links",
	Long: `Get analytics for all shortened links or a specific link.

Examples:
  ayrshare analytics link
  ayrshare analytics link yC0fTl`,
	RunE: func(cmd *cobra.Command, args []string) error {
		c := newClient()
		path := "/links"
		if len(args) > 0 {
			path += "/" + args[0]
		}
		return handleResult(c.Get(path, nil))
	},
}

func init() {
	rootCmd.AddCommand(analyticsCmd)
	analyticsCmd.AddCommand(analyticsPostCmd, analyticsSocialCmd, analyticsSocialByIDCmd, analyticsLinkCmd)

	analyticsPostCmd.Flags().String("platforms", "", "Comma-separated platforms to filter")

	f := analyticsSocialByIDCmd.Flags()
	f.String("id", "", "Social platform post ID")
	f.String("ids", "", "Comma-separated social post IDs (max 100)")
	f.String("platform", "", "Platform (twitter, facebook, instagram, etc.)")
}
