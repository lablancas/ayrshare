package cmd

import (
	"net/url"

	"github.com/spf13/cobra"
)

var historyCmd = &cobra.Command{
	Use:   "history",
	Short: "Retrieve post history",
	Long: `Retrieve posts from your connected social media accounts. Includes posts
published through Ayrshare and posts made directly on the social networks.

Filter by status (success, error, pending, deleted), platform, or date range.`,
}

var historyListCmd = &cobra.Command{
	Use:   "list",
	Short: "Get history of posts sent via Ayrshare",
	Long: `Retrieve post history with optional filters.

Examples:
  ayrshare history list
  ayrshare history list --limit 50
  ayrshare history list --status success --platform twitter
  ayrshare history list --last-days 7`,
	RunE: func(cmd *cobra.Command, args []string) error {
		c := newClient()
		q := url.Values{}

		if v, _ := cmd.Flags().GetString("limit"); v != "" {
			q.Set("limit", v)
		}
		if v, _ := cmd.Flags().GetString("status"); v != "" {
			q.Set("status", v)
		}
		if v, _ := cmd.Flags().GetString("platform"); v != "" {
			q.Set("platform", v)
		}
		if v, _ := cmd.Flags().GetString("last-days"); v != "" {
			q.Set("lastDays", v)
		}

		return handleResult(c.Get("/history", q))
	},
}

var historyGetCmd = &cobra.Command{
	Use:   "get <post-id>",
	Short: "Get history for a specific post by Ayrshare ID",
	Long: `Retrieve the full history for a single post, including status, post parameters,
platform results, and timestamps.

Examples:
  ayrshare history get PmrbzuYh1hdKMc52zC8`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		c := newClient()
		return handleResult(c.Get("/history/"+args[0], nil))
	},
}

var historyPlatformCmd = &cobra.Command{
	Use:   "platform <platform>",
	Short: "Get post history for a specific social platform",
	Long: `Fetch posts and analytics for a platform (including posts not made via Ayrshare).

Platforms: bluesky, facebook, instagram, linkedin, pinterest, snapchat, threads, tiktok, twitter, youtube

Examples:
  ayrshare history platform instagram
  ayrshare history platform twitter --limit 50`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		c := newClient()
		q := url.Values{}
		if v, _ := cmd.Flags().GetString("limit"); v != "" {
			q.Set("limit", v)
		}
		if v, _ := cmd.Flags().GetBool("skip-analytics"); v {
			q.Set("skipAnalytics", "true")
		}
		return handleResult(c.Get("/history/"+args[0], q))
	},
}

func init() {
	rootCmd.AddCommand(historyCmd)
	historyCmd.AddCommand(historyListCmd, historyGetCmd, historyPlatformCmd)

	f := historyListCmd.Flags()
	f.String("limit", "", "Number of records to return")
	f.String("status", "", "Filter by status (success, error, pending, deleted)")
	f.String("platform", "", "Filter by platform")
	f.String("last-days", "", "Return posts from the last N days")

	pf := historyPlatformCmd.Flags()
	pf.String("limit", "", "Number of records to return")
	pf.Bool("skip-analytics", false, "Skip gathering analytics (faster)")
}
