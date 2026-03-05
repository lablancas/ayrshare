package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

var brandCmd = &cobra.Command{
	Use:   "brand",
	Short: "Look up public social media profile data",
	Long: `Retrieve public information for any social media profile (competitive analysis).

Platforms: bluesky, facebook, instagram, linkedin, twitter, youtube

Examples:
  ayrshare brand --username "taylorswift" --platform instagram
  ayrshare brand --username "Google" --platform twitter`,
	RunE: func(cmd *cobra.Command, args []string) error {
		c := newClient()
		username, _ := cmd.Flags().GetString("username")
		platform, _ := cmd.Flags().GetString("platform")

		if username == "" || platform == "" {
			return fmt.Errorf("--username and --platform are required")
		}

		body := map[string]interface{}{
			"platforms": []string{platform},
			"userName":  username,
		}
		return handleResult(c.Post("/brand", body))
	},
}

func init() {
	rootCmd.AddCommand(brandCmd)
	brandCmd.Flags().String("username", "", "Social media username to look up")
	brandCmd.Flags().String("platform", "", "Platform to search")
}
