package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

var hashtagsCmd = &cobra.Command{
	Use:   "hashtags",
	Short: "Generate relevant hashtags for a post",
	Long: `Auto-generate hashtags based on your post content using AI.

Examples:
  ayrshare hashtags --text "Beautiful sunset at the beach today"
  ayrshare hashtags --text "New product launch" --max 5`,
	RunE: func(cmd *cobra.Command, args []string) error {
		c := newClient()
		text, _ := cmd.Flags().GetString("text")
		language, _ := cmd.Flags().GetString("language")
		max, _ := cmd.Flags().GetInt("max")

		if text == "" {
			return fmt.Errorf("--text is required")
		}

		body := map[string]interface{}{"post": text}
		if language != "" {
			body["language"] = language
		}
		if max > 0 {
			body["max"] = max
		}

		return handleResult(c.Post("/hashtags", body))
	},
}

func init() {
	rootCmd.AddCommand(hashtagsCmd)
	hashtagsCmd.Flags().String("text", "", "Post text to generate hashtags for")
	hashtagsCmd.Flags().String("language", "", "Language hint for hashtags")
	hashtagsCmd.Flags().Int("max", 0, "Maximum number of hashtags")
}
