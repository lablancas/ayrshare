package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

var generateCmd = &cobra.Command{
	Use:   "generate",
	Short: "AI-powered content generation tools",
	Long: `AI-powered utilities for creating and enhancing social media content.

Generate new posts from prompts, rewrite existing posts with variations,
transcribe videos, and create alt text for images. Powered by OpenAI.
Requires the Max Pack add-on for some features.`,
}

var generatePostCmd = &cobra.Command{
	Use:   "post",
	Short: "Generate a social media post using AI",
	Long: `Generate a new post from a text prompt or image URLs.

Examples:
  ayrshare generate post --text "Write a post about sustainable fashion"
  ayrshare generate post --text "Summarize this article" --image-urls "https://example.com/img.jpg"`,
	RunE: func(cmd *cobra.Command, args []string) error {
		c := newClient()
		text, _ := cmd.Flags().GetString("text")
		imageURLs, _ := cmd.Flags().GetStringSlice("image-urls")

		if text == "" && len(imageURLs) == 0 {
			return fmt.Errorf("--text or --image-urls is required")
		}

		body := map[string]interface{}{}
		if text != "" {
			body["text"] = text
		}
		if len(imageURLs) > 0 {
			body["imageUrls"] = imageURLs
		}

		return handleResult(c.Post("/generate/post", body))
	},
}

var generateRewriteCmd = &cobra.Command{
	Use:   "rewrite",
	Short: "Generate variations of a post using AI",
	Long: `Rewrite a post with options for emojis, hashtags, and character limits.

Examples:
  ayrshare generate rewrite --text "Check out our new product launch!"
  ayrshare generate rewrite --text "Big news today" --emojis --hashtags --count 3`,
	RunE: func(cmd *cobra.Command, args []string) error {
		c := newClient()
		text, _ := cmd.Flags().GetString("text")
		emojis, _ := cmd.Flags().GetBool("emojis")
		hashtags, _ := cmd.Flags().GetBool("hashtags")
		twitter, _ := cmd.Flags().GetBool("twitter")
		count, _ := cmd.Flags().GetInt("count")

		if text == "" {
			return fmt.Errorf("--text is required")
		}

		body := buildMap(
			"post", text,
			"emojis", emojis,
			"hashtags", hashtags,
			"twitter", twitter,
			"rewrites", count,
		)

		return handleResult(c.Post("/generate/rewrite", body))
	},
}

var generateTranscribeCmd = &cobra.Command{
	Use:   "transcribe",
	Short: "Transcribe a video using AI",
	Long: `Generate a transcription and title from a video uploaded to Ayrshare.

Examples:
  ayrshare generate transcribe --url "https://media.ayrshare.com/video.mp4"`,
	RunE: func(cmd *cobra.Command, args []string) error {
		c := newClient()
		videoURL, _ := cmd.Flags().GetString("url")
		if videoURL == "" {
			return fmt.Errorf("--url is required (must be an Ayrshare-hosted video)")
		}

		body := map[string]interface{}{"videoUrl": videoURL}
		return handleResult(c.Post("/generate/transcribe", body))
	},
}

var generateAltTextCmd = &cobra.Command{
	Use:   "alt-text",
	Short: "Generate alt text for an image using AI",
	Long: `Create accessible alt text for images.

Examples:
  ayrshare generate alt-text --url "https://example.com/photo.jpg"
  ayrshare generate alt-text --url "https://example.com/photo.jpg" --language "es" --keywords "sunset,beach"`,
	RunE: func(cmd *cobra.Command, args []string) error {
		c := newClient()
		imageURL, _ := cmd.Flags().GetString("url")
		language, _ := cmd.Flags().GetString("language")
		keywords, _ := cmd.Flags().GetString("keywords")

		if imageURL == "" {
			return fmt.Errorf("--url is required")
		}

		body := map[string]interface{}{"url": imageURL}
		if language != "" {
			body["language"] = language
		}
		if keywords != "" {
			body["keywords"] = parsePlatforms(keywords)
		}

		return handleResult(c.Post("/generate/altText", body))
	},
}

func init() {
	rootCmd.AddCommand(generateCmd)
	generateCmd.AddCommand(generatePostCmd, generateRewriteCmd, generateTranscribeCmd, generateAltTextCmd)

	pf := generatePostCmd.Flags()
	pf.String("text", "", "Text prompt for generation")
	pf.StringSlice("image-urls", nil, "Image URLs as input")

	rf := generateRewriteCmd.Flags()
	rf.String("text", "", "Post text to rewrite")
	rf.Bool("emojis", false, "Add emojis")
	rf.Bool("hashtags", false, "Add hashtags")
	rf.Bool("twitter", false, "Constrain to 280 characters")
	rf.Int("count", 0, "Number of rewrites (1-5)")

	generateTranscribeCmd.Flags().String("url", "", "Ayrshare-hosted video URL")

	af := generateAltTextCmd.Flags()
	af.String("url", "", "Image URL")
	af.String("language", "", "Language for alt text (e.g. en, es)")
	af.String("keywords", "", "Comma-separated keywords to include")
}
