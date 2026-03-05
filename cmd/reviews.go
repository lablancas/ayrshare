package cmd

import (
	"fmt"
	"net/url"

	"github.com/spf13/cobra"
)

var reviewsCmd = &cobra.Command{
	Use:   "reviews",
	Short: "Manage reviews on Google Business Profile and Facebook",
	Long: `Retrieve, reply to, and delete replies on reviews for your connected accounts.

Currently supports Google Business Profile (gmb) and Facebook Page reviews.
You can only delete replies you made — the reviews themselves cannot be
removed via the API.`,
}

var reviewsListCmd = &cobra.Command{
	Use:   "list",
	Short: "Get all reviews for a platform",
	Long: `Retrieve all reviews. Supports Facebook and Google Business Profile.

Examples:
  ayrshare reviews list --platform gmb
  ayrshare reviews list --platform facebook`,
	RunE: func(cmd *cobra.Command, args []string) error {
		c := newClient()
		platform, _ := cmd.Flags().GetString("platform")
		if platform == "" {
			return fmt.Errorf("--platform is required (gmb or facebook)")
		}
		q := url.Values{"platform": {platform}}
		return handleResult(c.Get("/reviews", q))
	},
}

var reviewsGetCmd = &cobra.Command{
	Use:   "get <review-id>",
	Short: "Get a single review",
	Long: `Retrieve a single review by ID (currently Google Business Profile only).

Examples:
  ayrshare reviews get <review-id> --platform gmb`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		c := newClient()
		platform, _ := cmd.Flags().GetString("platform")
		q := url.Values{}
		if platform != "" {
			q.Set("platform", platform)
		}
		return handleResult(c.Get("/reviews/"+args[0], q))
	},
}

var reviewsReplyCmd = &cobra.Command{
	Use:   "reply",
	Short: "Reply to a review",
	Long: `Add a reply to a review on Google Business Profile or Facebook.

Examples:
  ayrshare reviews reply --review-id <id> --platform gmb --reply "Thank you for the feedback!"`,
	RunE: func(cmd *cobra.Command, args []string) error {
		c := newClient()
		reviewID, _ := cmd.Flags().GetString("review-id")
		platform, _ := cmd.Flags().GetString("platform")
		reply, _ := cmd.Flags().GetString("reply")

		if reviewID == "" || platform == "" || reply == "" {
			return fmt.Errorf("--review-id, --platform, and --reply are all required")
		}

		body := map[string]interface{}{
			"reviewId": reviewID,
			"platform": platform,
			"reply":    reply,
		}
		return handleResult(c.Post("/reviews", body))
	},
}

var reviewsDeleteCmd = &cobra.Command{
	Use:   "delete",
	Short: "Delete a review reply",
	Long: `Delete a reply you made on a review (Google Business Profile only).

Examples:
  ayrshare reviews delete --review-id <id> --platform gmb`,
	RunE: func(cmd *cobra.Command, args []string) error {
		c := newClient()
		reviewID, _ := cmd.Flags().GetString("review-id")
		platform, _ := cmd.Flags().GetString("platform")

		if reviewID == "" || platform == "" {
			return fmt.Errorf("--review-id and --platform are required")
		}

		body := map[string]interface{}{
			"reviewId": reviewID,
			"platform": platform,
		}
		return handleResult(c.Delete("/reviews", body))
	},
}

func init() {
	rootCmd.AddCommand(reviewsCmd)
	reviewsCmd.AddCommand(reviewsListCmd, reviewsGetCmd, reviewsReplyCmd, reviewsDeleteCmd)

	reviewsListCmd.Flags().String("platform", "", "Platform (gmb, facebook)")
	reviewsGetCmd.Flags().String("platform", "gmb", "Platform")

	rf := reviewsReplyCmd.Flags()
	rf.String("review-id", "", "Review ID to reply to")
	rf.String("platform", "", "Platform (gmb, facebook)")
	rf.String("reply", "", "Reply text")

	df := reviewsDeleteCmd.Flags()
	df.String("review-id", "", "Review ID whose reply to delete")
	df.String("platform", "", "Platform (gmb)")
}
