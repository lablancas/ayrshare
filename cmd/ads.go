package cmd

import (
	"encoding/json"
	"fmt"
	"net/url"

	"github.com/spf13/cobra"
)

var adsCmd = &cobra.Command{
	Use:   "ads",
	Short: "Manage Facebook ads (boost posts, track performance)",
	Long: `The Ads API allows you to boost Facebook posts as paid ads directly from Ayrshare.

Requires the paid Ads add-on. Users must have linked a payment method at Facebook.
Use these commands to boost posts, manage ad status, track spend and performance,
and look up targeting data (interests, regions, cities).`,
}

var adsBoostCmd = &cobra.Command{
	Use:   "boost",
	Short: "Boost a Facebook post as an ad",
	Long: `Boost an existing Facebook post as a paid ad. Either --post-id (Ayrshare post ID)
or --fb-post-id (Facebook post ID) is required. Minimum runtime is 30 hours.
Daily budget minimum is $1 USD. Goals: engagement (likes, comments, shares),
interactions (clicks, messages), awareness_views (video views), awareness_audience (reach).

Examples:
  ayrshare ads boost --account-id act_123 --post-id abc --budget 10 --goal engagement --countries US,CA
  ayrshare ads boost --account-id act_123 --fb-post-id 123_456 --ad-name "Summer Sale" --budget 25 --status active
  ayrshare ads boost --account-id act_123 --post-id abc --body '{"accountId":"act_123","postId":"abc","budget":"10"}'`,
	RunE: func(cmd *cobra.Command, args []string) error {
		c := newClient()

		if bodyStr, _ := cmd.Flags().GetString("body"); bodyStr != "" {
			var body json.RawMessage
			if err := json.Unmarshal([]byte(bodyStr), &body); err != nil {
				return fmt.Errorf("invalid --body JSON: %w", err)
			}
			return handleResult(c.Post("/ads/facebook/boost", body))
		}

		accountID, _ := cmd.Flags().GetString("account-id")
		postID, _ := cmd.Flags().GetString("post-id")
		fbPostID, _ := cmd.Flags().GetString("fb-post-id")
		adName, _ := cmd.Flags().GetString("ad-name")
		budget, _ := cmd.Flags().GetString("budget")
		bidAmount, _ := cmd.Flags().GetString("bid-amount")
		goal, _ := cmd.Flags().GetString("goal")
		status, _ := cmd.Flags().GetString("status")
		countries, _ := cmd.Flags().GetStringSlice("countries")

		if accountID == "" {
			return fmt.Errorf("--account-id is required")
		}
		if postID == "" && fbPostID == "" {
			return fmt.Errorf("either --post-id or --fb-post-id is required")
		}

		body := buildMap(
			"accountId", accountID,
			"postId", postID,
			"fbPostId", fbPostID,
			"adName", adName,
			"budget", budget,
			"bidAmount", bidAmount,
			"goal", goal,
			"status", status,
			"countries", countries,
		)

		return handleResult(c.Post("/ads/facebook/boost", body))
	},
}

var adsGetCmd = &cobra.Command{
	Use:   "get",
	Short: "Get boosted ads and their performance",
	Long: `Retrieve boosted ads with real-time metrics including status, spend, and preview links.
Filter by account or Ayrshare post ID.

Examples:
  ayrshare ads get --account-id act_123
  ayrshare ads get --account-id act_123 --post-id abc --limit 20`,
	RunE: func(cmd *cobra.Command, args []string) error {
		c := newClient()
		q := url.Values{}

		if v, _ := cmd.Flags().GetString("account-id"); v != "" {
			q.Set("accountId", v)
		}
		if v, _ := cmd.Flags().GetString("post-id"); v != "" {
			q.Set("postId", v)
		}
		if v, _ := cmd.Flags().GetInt("limit"); v > 0 {
			q.Set("limit", fmt.Sprintf("%d", v))
		}

		return handleResult(c.Get("/ads/facebook/ads", q))
	},
}

var adsUpdateCmd = &cobra.Command{
	Use:   "update",
	Short: "Update an ad's status",
	Long: `Change an ad's status to active, paused, deleted, or archived.

Examples:
  ayrshare ads update --ad-id ad_123 --status paused
  ayrshare ads update --ad-id ad_123 --status active`,
	RunE: func(cmd *cobra.Command, args []string) error {
		c := newClient()

		adID, _ := cmd.Flags().GetString("ad-id")
		status, _ := cmd.Flags().GetString("status")

		if adID == "" {
			return fmt.Errorf("--ad-id is required")
		}
		if status == "" {
			return fmt.Errorf("--status is required (active, paused, deleted, archived)")
		}

		body := map[string]interface{}{
			"adId":   adID,
			"status": status,
		}

		return handleResult(c.Put("/ads/facebook/ads", body))
	},
}

var adsHistoryCmd = &cobra.Command{
	Use:   "history",
	Short: "Get ad spend and performance history",
	Long: `Retrieve daily breakdowns of ad spend and performance. Only returns ads created
via the boost endpoint. Filter by account, ad, post, or date range.

Examples:
  ayrshare ads history --account-id act_123 --start-date 2026-01-01
  ayrshare ads history --ad-id ad_123 --limit 30
  ayrshare ads history --account-id act_123 --start-date 2026-01-01 --end-date 2026-01-31`,
	RunE: func(cmd *cobra.Command, args []string) error {
		c := newClient()
		q := url.Values{}

		if v, _ := cmd.Flags().GetString("account-id"); v != "" {
			q.Set("accountId", v)
		}
		if v, _ := cmd.Flags().GetString("ad-id"); v != "" {
			q.Set("adId", v)
		}
		if v, _ := cmd.Flags().GetString("post-id"); v != "" {
			q.Set("postId", v)
		}
		if v, _ := cmd.Flags().GetString("fb-post-id"); v != "" {
			q.Set("fbPostId", v)
		}
		if v, _ := cmd.Flags().GetInt("limit"); v > 0 {
			q.Set("limit", fmt.Sprintf("%d", v))
		}
		if v, _ := cmd.Flags().GetString("start-date"); v != "" {
			q.Set("startDate", v)
		}
		if v, _ := cmd.Flags().GetString("end-date"); v != "" {
			q.Set("endDate", v)
		}

		return handleResult(c.Get("/ads/facebook/history", q))
	},
}

var adsAccountsCmd = &cobra.Command{
	Use:   "accounts",
	Short: "List Facebook ad accounts",
	Long: `Retrieve available Facebook ad accounts with metrics. Results are cached for 10 minutes.

Examples:
  ayrshare ads accounts
  ayrshare ads accounts --limit 50`,
	RunE: func(cmd *cobra.Command, args []string) error {
		c := newClient()
		q := url.Values{}

		if v, _ := cmd.Flags().GetInt("limit"); v > 0 {
			q.Set("limit", fmt.Sprintf("%d", v))
		}

		return handleResult(c.Get("/ads/facebook/accounts", q))
	},
}

var adsInterestsCmd = &cobra.Command{
	Use:   "interests <search-term>",
	Short: "Search Facebook ad targeting interests",
	Long: `Look up interest IDs for use in boost targeting. Results are cached for 10 minutes.
Use the returned IDs when building boost requests with interest targeting.

Examples:
  ayrshare ads interests "fitness"
  ayrshare ads interests "cooking" --limit 15`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		c := newClient()
		q := url.Values{}
		q.Set("search", args[0])

		if v, _ := cmd.Flags().GetInt("limit"); v > 0 {
			q.Set("limit", fmt.Sprintf("%d", v))
		}

		return handleResult(c.Get("/ads/facebook/interests", q))
	},
}

var adsRegionsCmd = &cobra.Command{
	Use:   "regions",
	Short: "Search regions for ad targeting",
	Long: `Look up Facebook region keys for targeting when boosting ads.
Filter by country code or search term.

Examples:
  ayrshare ads regions --country US
  ayrshare ads regions --country US --search "California"`,
	RunE: func(cmd *cobra.Command, args []string) error {
		c := newClient()
		q := url.Values{}

		if v, _ := cmd.Flags().GetString("country"); v != "" {
			q.Set("country", v)
		}
		if v, _ := cmd.Flags().GetString("search"); v != "" {
			q.Set("search", v)
		}

		return handleResult(c.Get("/ads/facebook/regions", q))
	},
}

var adsCitiesCmd = &cobra.Command{
	Use:   "cities",
	Short: "Search cities for ad targeting",
	Long: `Look up Facebook city keys for targeting with radius support.
Use when building boost requests with geographic targeting.

Examples:
  ayrshare ads cities --country US --search "New York"
  ayrshare ads cities --country US --limit 25`,
	RunE: func(cmd *cobra.Command, args []string) error {
		c := newClient()
		q := url.Values{}

		if v, _ := cmd.Flags().GetString("country"); v != "" {
			q.Set("country", v)
		}
		if v, _ := cmd.Flags().GetString("search"); v != "" {
			q.Set("search", v)
		}
		if v, _ := cmd.Flags().GetInt("limit"); v > 0 {
			q.Set("limit", fmt.Sprintf("%d", v))
		}

		return handleResult(c.Get("/ads/facebook/cities", q))
	},
}

var adsDsaCmd = &cobra.Command{
	Use:   "dsa",
	Short: "Get DSA recommendations for EU ad compliance",
	Long: `Returns recommended beneficiary and payor values for boosting ads under the EU
Digital Services Act (DSA). Use these values when boosting to comply with EU
ad transparency requirements.

Examples:
  ayrshare ads dsa
  ayrshare ads dsa --account-id act_123`,
	RunE: func(cmd *cobra.Command, args []string) error {
		c := newClient()
		q := url.Values{}

		if v, _ := cmd.Flags().GetString("account-id"); v != "" {
			q.Set("accountId", v)
		}

		return handleResult(c.Get("/ads/facebook/dsa", q))
	},
}

func init() {
	rootCmd.AddCommand(adsCmd)
	adsCmd.AddCommand(
		adsBoostCmd,
		adsGetCmd,
		adsUpdateCmd,
		adsHistoryCmd,
		adsAccountsCmd,
		adsInterestsCmd,
		adsRegionsCmd,
		adsCitiesCmd,
		adsDsaCmd,
	)

	// ads boost
	bf := adsBoostCmd.Flags()
	bf.String("account-id", "", "Facebook ad account ID (required)")
	bf.String("post-id", "", "Ayrshare post ID")
	bf.String("fb-post-id", "", "Facebook post ID")
	bf.String("ad-name", "", "Ad name")
	bf.String("budget", "", "Daily budget in USD")
	bf.String("bid-amount", "", "Max bid in USD")
	bf.String("goal", "", "Goal: engagement, interactions, awareness_views, awareness_audience")
	bf.String("status", "", "Status: active, paused")
	bf.StringSlice("countries", nil, "Target countries (e.g. US,CA)")
	bf.String("body", "", "Raw JSON body (overrides all other flags)")

	// ads get
	adsGetCmd.Flags().String("account-id", "", "Filter by Facebook ad account ID")
	adsGetCmd.Flags().String("post-id", "", "Filter by Ayrshare post ID")
	adsGetCmd.Flags().Int("limit", 0, "Maximum number of results")

	// ads update
	adsUpdateCmd.Flags().String("ad-id", "", "Ad ID to update (required)")
	adsUpdateCmd.Flags().String("status", "", "New status: active, paused, deleted, archived (required)")

	// ads history
	hf := adsHistoryCmd.Flags()
	hf.String("account-id", "", "Filter by Facebook ad account ID")
	hf.String("ad-id", "", "Filter by ad ID")
	hf.String("post-id", "", "Filter by Ayrshare post ID")
	hf.String("fb-post-id", "", "Filter by Facebook post ID")
	hf.Int("limit", 0, "Maximum number of results")
	hf.String("start-date", "", "Start date (e.g. 2026-01-01)")
	hf.String("end-date", "", "End date (e.g. 2026-01-31)")

	// ads accounts
	adsAccountsCmd.Flags().Int("limit", 0, "Maximum number of results")

	// ads interests
	adsInterestsCmd.Flags().Int("limit", 0, "Maximum number of results")

	// ads regions
	adsRegionsCmd.Flags().String("country", "", "Filter by country code")
	adsRegionsCmd.Flags().String("search", "", "Search term")

	// ads cities
	cf := adsCitiesCmd.Flags()
	cf.String("country", "", "Filter by country code")
	cf.String("search", "", "Search term")
	cf.Int("limit", 0, "Maximum number of results")

	// ads dsa
	adsDsaCmd.Flags().String("account-id", "", "Optional Facebook ad account ID")
}
