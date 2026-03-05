package cmd

import (
	"github.com/spf13/cobra"
)

var postRedditFlairCmd = &cobra.Command{
	Use:   "reddit-flair <subreddit>",
	Short: "Get Reddit flair options for a subreddit",
	Long: `Retrieve flair IDs for a subreddit. Some subreddits require flair to be added to posts. Use the returned flair ID in the redditOptions when posting.

Examples:
  ayrshare post reddit-flair gaming`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		c := newClient()
		return handleResult(c.Get("/post/redditFlair/"+args[0], nil))
	},
}

func init() {
	postCmd.AddCommand(postRedditFlairCmd)
}
