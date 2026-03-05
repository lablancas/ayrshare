package cmd

import (
	"github.com/spf13/cobra"
)

var linksCmd = &cobra.Command{
	Use:   "links",
	Short: "Shorten links and view link analytics",
	Long: `Shorten URLs for use in social media posts and track click analytics.

Shortened links provide click counts, browser type, and audience insights.
The same URL always produces the same short link; append a unique query
parameter to generate distinct links for tracking.`,
}

var linksCreateCmd = &cobra.Command{
	Use:   "create <url>",
	Short: "Create a shortened link",
	Long: `Shorten a URL and get analytics tracking.

Examples:
  ayrshare links create "https://example.com/my-long-page"`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		c := newClient()
		utmSource, _ := cmd.Flags().GetString("utm-source")
		utmMedium, _ := cmd.Flags().GetString("utm-medium")
		utmCampaign, _ := cmd.Flags().GetString("utm-campaign")

		body := map[string]interface{}{"url": args[0]}
		if utmSource != "" {
			body["utmSource"] = utmSource
		}
		if utmMedium != "" {
			body["utmMedium"] = utmMedium
		}
		if utmCampaign != "" {
			body["utmCampaign"] = utmCampaign
		}

		return handleResult(c.Post("/links", body))
	},
}

var linksAnalyticsCmd = &cobra.Command{
	Use:   "analytics [link-id]",
	Short: "Get analytics for shortened links",
	Long: `Get click analytics for all shortened links or a specific link.

Examples:
  ayrshare links analytics
  ayrshare links analytics yC0fTl`,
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
	rootCmd.AddCommand(linksCmd)
	linksCmd.AddCommand(linksCreateCmd, linksAnalyticsCmd)

	f := linksCreateCmd.Flags()
	f.String("utm-source", "", "UTM source parameter")
	f.String("utm-medium", "", "UTM medium parameter")
	f.String("utm-campaign", "", "UTM campaign parameter")

}
