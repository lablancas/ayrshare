package cmd

import (
	"github.com/spf13/cobra"
)

var userCmd = &cobra.Command{
	Use:   "user",
	Short: "Get user profile details and linked social accounts",
	Long: `Retrieve information about the authenticated user or a user profile,
including linked social accounts, usernames, and usage metrics.

Examples:
  ayrshare user
  ayrshare user --profile-key <key>`,
	RunE: func(cmd *cobra.Command, args []string) error {
		c := newClient()
		return handleResult(c.Get("/user", nil))
	},
}

var userBatchCmd = &cobra.Command{
	Use:   "batch",
	Short: "Batch retrieve data for all user profiles",
	Long: `Get a pre-signed URL containing data for all user profiles.
Useful as an alternative to calling /user for each profile individually.
The URL expires after 7 days. A new file can be generated every 3 hours.

Examples:
  ayrshare user batch`,
	RunE: func(cmd *cobra.Command, args []string) error {
		c := newClient()
		return handleResult(c.Get("/user/batch", nil))
	},
}

func init() {
	rootCmd.AddCommand(userCmd)
	userCmd.AddCommand(userBatchCmd)
}
