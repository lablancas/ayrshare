package cmd

import (
	"fmt"
	"net/url"

	"github.com/spf13/cobra"
)

var commentsCmd = &cobra.Command{
	Use:   "comments",
	Short: "Manage comments on social media posts",
	Long: `Post, retrieve, reply to, and delete comments on your social media posts.

Supports both Ayrshare Post IDs and native Social Post IDs. Use --social-id
when working with posts not created through Ayrshare.

Supported platforms: Bluesky, Facebook, Instagram, LinkedIn, Reddit, TikTok,
X/Twitter, and YouTube.`,
}

var commentsGetCmd = &cobra.Command{
	Use:   "get <post-id>",
	Short: "Get comments on a post",
	Long: `Get comments using an Ayrshare Post ID or Social Post ID.

Examples:
  ayrshare comments get <ayrshare-post-id>
  ayrshare comments get <social-post-id> --platform instagram --social-id`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		c := newClient()
		q := url.Values{}
		if v, _ := cmd.Flags().GetString("platform"); v != "" {
			q.Set("platform", v)
		}
		if v, _ := cmd.Flags().GetBool("social-id"); v {
			q.Set("searchPlatformId", "true")
		}
		return handleResult(c.Get("/comments/"+args[0], q))
	},
}

var commentsAddCmd = &cobra.Command{
	Use:   "add <post-id>",
	Short: "Add a comment to a post",
	Long: `Post a comment on a social media post.

Examples:
  ayrshare comments add <post-id> --comment "Great post!" --platforms instagram,facebook
  ayrshare comments add <social-post-id> --comment "Nice!" --platforms twitter --social-id`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		c := newClient()
		comment, _ := cmd.Flags().GetString("comment")
		platforms, _ := cmd.Flags().GetString("platforms")
		socialID, _ := cmd.Flags().GetBool("social-id")

		if comment == "" {
			return fmt.Errorf("--comment is required")
		}

		body := map[string]interface{}{
			"comment": comment,
		}
		if p := parsePlatforms(platforms); len(p) > 0 {
			body["platforms"] = p
		}
		if socialID {
			body["searchPlatformId"] = true
		}

		return handleResult(c.Post("/comments/"+args[0], body))
	},
}

var commentsReplyCmd = &cobra.Command{
	Use:   "reply <comment-id>",
	Short: "Reply to a comment",
	Long: `Reply to a comment using an Ayrshare Comment ID or Social Comment ID.

Examples:
  ayrshare comments reply <comment-id> --comment "Thanks!" --platforms facebook`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		c := newClient()
		comment, _ := cmd.Flags().GetString("comment")
		platforms, _ := cmd.Flags().GetString("platforms")

		if comment == "" {
			return fmt.Errorf("--comment is required")
		}

		body := map[string]interface{}{"comment": comment}
		if p := parsePlatforms(platforms); len(p) > 0 {
			body["platforms"] = p
		}

		return handleResult(c.Post("/comments/"+args[0]+"/reply", body))
	},
}

var commentsDeleteCmd = &cobra.Command{
	Use:   "delete",
	Short: "Delete comments on a post",
	Long: `Delete a single comment or all comments under a post.

Examples:
  ayrshare comments delete --id <post-id>
  ayrshare comments delete --id <post-id> --comment-id <comment-id>
  ayrshare comments delete --id <social-post-id> --comment-id <social-comment-id> --social-id --platforms instagram`,
	RunE: func(cmd *cobra.Command, args []string) error {
		c := newClient()
		id, _ := cmd.Flags().GetString("id")
		commentID, _ := cmd.Flags().GetString("comment-id")
		socialID, _ := cmd.Flags().GetBool("social-id")
		platforms, _ := cmd.Flags().GetString("platforms")

		if id == "" {
			return fmt.Errorf("--id is required")
		}

		body := map[string]interface{}{"id": id}
		if commentID != "" {
			body["commentId"] = commentID
		}
		if socialID {
			body["searchPlatformId"] = true
		}
		if p := parsePlatforms(platforms); len(p) > 0 {
			body["platforms"] = p
		}

		return handleResult(c.Delete("/comments", body))
	},
}

func init() {
	rootCmd.AddCommand(commentsCmd)
	commentsCmd.AddCommand(commentsGetCmd, commentsAddCmd, commentsReplyCmd, commentsDeleteCmd)

	gf := commentsGetCmd.Flags()
	gf.String("platform", "", "Platform filter")
	gf.Bool("social-id", false, "Treat the ID as a social platform ID")

	af := commentsAddCmd.Flags()
	af.String("comment", "", "Comment text")
	af.String("platforms", "", "Comma-separated platforms")
	af.Bool("social-id", false, "Treat the post ID as a social platform ID")

	rf := commentsReplyCmd.Flags()
	rf.String("comment", "", "Reply text")
	rf.String("platforms", "", "Comma-separated platforms")

	df := commentsDeleteCmd.Flags()
	df.String("id", "", "Post ID")
	df.String("comment-id", "", "Specific comment ID to delete")
	df.Bool("social-id", false, "Treat IDs as social platform IDs")
	df.String("platforms", "", "Comma-separated platforms")
}
