package cmd

import (
	"github.com/spf13/cobra"
)

var feedCmd = &cobra.Command{
	Use:   "feed",
	Short: "Manage RSS feeds for automated posting",
	Long: `Subscribe to RSS feeds for automatic social media posting. New entries
are checked approximately every 10 minutes.

Supports standard RSS, Substack newsletters, and YouTube channel feeds.
Posts are sent to connected accounts: Bluesky, Facebook, Instagram, LinkedIn,
Pinterest, Telegram, and X/Twitter.`,
}

var feedAddCmd = &cobra.Command{
	Use:   "add <rss-url>",
	Short: "Add an RSS feed for automated posting",
	Long: `Subscribe to an RSS feed for automatic social media posting.

Supported types: rss, substack, youtube

Examples:
  ayrshare feed add "https://example.com/feed.xml"
  ayrshare feed add "https://www.youtube.com/feeds/videos.xml?channel_id=UC..." --type youtube
  ayrshare feed add "https://example.substack.com/feed" --type substack --auto-hashtag --use-image`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		c := newClient()
		feedType, _ := cmd.Flags().GetString("type")
		useImage, _ := cmd.Flags().GetBool("use-image")
		autoHashtag, _ := cmd.Flags().GetBool("auto-hashtag")
		platforms, _ := cmd.Flags().GetString("platforms")

		body := map[string]interface{}{"url": args[0]}
		if feedType != "" {
			body["type"] = feedType
		}
		if useImage {
			body["useFirstImage"] = true
		}
		if autoHashtag {
			body["autoHashtag"] = true
		}
		if p := parsePlatforms(platforms); len(p) > 0 {
			body["platforms"] = p
		}

		return handleResult(c.Post("/feed", body))
	},
}

var feedListCmd = &cobra.Command{
	Use:   "list",
	Short: "List all registered RSS feeds",
	Long: `Retrieve all RSS feeds registered for automated posting, including
their URLs, types, and configuration.

Examples:
  ayrshare feed list`,
	RunE: func(cmd *cobra.Command, args []string) error {
		c := newClient()
		return handleResult(c.Get("/feed", nil))
	},
}

var feedUpdateCmd = &cobra.Command{
	Use:   "update <feed-id>",
	Short: "Update an RSS feed's settings",
	Long: `Update settings for an existing RSS feed.

Examples:
  ayrshare feed update <id> --use-image --auto-hashtag`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		c := newClient()
		useImage, _ := cmd.Flags().GetBool("use-image")
		autoHashtag, _ := cmd.Flags().GetBool("auto-hashtag")

		body := map[string]interface{}{"id": args[0]}
		if cmd.Flags().Changed("use-image") {
			body["useFirstImage"] = useImage
		}
		if cmd.Flags().Changed("auto-hashtag") {
			body["autoHashtag"] = autoHashtag
		}

		return handleResult(c.Put("/feed", body))
	},
}

var feedDeleteCmd = &cobra.Command{
	Use:   "delete <feed-id>",
	Short: "Delete an RSS feed",
	Long: `Remove an RSS feed subscription. The feed ID is returned when the feed is added.

Examples:
  ayrshare feed delete 4HZhptaD5`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		c := newClient()
		body := map[string]interface{}{"id": args[0]}
		return handleResult(c.Delete("/feed", body))
	},
}

func init() {
	rootCmd.AddCommand(feedCmd)
	feedCmd.AddCommand(feedAddCmd, feedListCmd, feedUpdateCmd, feedDeleteCmd)

	af := feedAddCmd.Flags()
	af.String("type", "rss", "Feed type (rss, substack, youtube)")
	af.Bool("use-image", false, "Include the first image from articles")
	af.Bool("auto-hashtag", false, "Auto-generate hashtags")
	af.String("platforms", "", "Comma-separated platforms to publish to")

	uf := feedUpdateCmd.Flags()
	uf.Bool("use-image", false, "Include the first image from articles")
	uf.Bool("auto-hashtag", false, "Auto-generate hashtags")

}
