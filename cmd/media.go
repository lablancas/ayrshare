package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

var mediaCmd = &cobra.Command{
	Use:   "media",
	Short: "Upload and manage images and videos",
	Long: `Upload images and videos to Ayrshare's media gallery, retrieve uploaded files,
get presigned URLs for large uploads, verify URLs, and resize images.

Uploaded media URLs can be used with "post create --media-urls". If your media
is already hosted externally (e.g. S3), you can skip uploading and pass the
URL directly to the post command.

Max upload size: 30MB via "upload", 5GB via "upload-url".`,
}

var mediaUploadCmd = &cobra.Command{
	Use:   "upload <file-path>",
	Short: "Upload an image or video file",
	Long: `Upload a file to Ayrshare's media gallery. Returns a URL for use with post create.

Examples:
  ayrshare media upload ./photo.jpg
  ayrshare media upload ./video.mp4 --name "promo.mp4" --description "Product demo"`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		c := newClient()
		name, _ := cmd.Flags().GetString("name")
		desc, _ := cmd.Flags().GetString("description")
		return handleResult(c.UploadFile("/media/upload", args[0], name, desc))
	},
}

var mediaListCmd = &cobra.Command{
	Use:   "list",
	Short: "List all media in the gallery",
	Long: `Retrieve all images and videos uploaded to the Ayrshare media gallery,
including resized images.

Examples:
  ayrshare media list`,
	RunE: func(cmd *cobra.Command, args []string) error {
		c := newClient()
		return handleResult(c.Get("/media", nil))
	},
}

var mediaUploadURLCmd = &cobra.Command{
	Use:   "upload-url",
	Short: "Get a presigned URL for large file uploads (>10MB, up to 5GB)",
	Long: `Get a presigned upload URL and access URL for large media files.

Examples:
  ayrshare media upload-url --content-type "video/mp4" --filename "big_video.mp4"`,
	RunE: func(cmd *cobra.Command, args []string) error {
		c := newClient()
		contentType, _ := cmd.Flags().GetString("content-type")
		fileName, _ := cmd.Flags().GetString("filename")

		if contentType == "" {
			return fmt.Errorf("--content-type is required (e.g. video/mp4, image/png)")
		}

		body := map[string]interface{}{
			"contentType": contentType,
		}
		if fileName != "" {
			body["fileName"] = fileName
		}

		return handleResult(c.Post("/media/uploadUrl", body))
	},
}

var mediaVerifyCmd = &cobra.Command{
	Use:   "verify <url>",
	Short: "Verify that an uploaded media URL exists",
	Long: `Check that a media file exists at the given URL. Use this after uploading
via "media upload-url" to confirm the file was received before posting.

Returns the content type of the media file if found.

Examples:
  ayrshare media verify "https://media.ayrshare.com/abc123/video.mp4"`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		c := newClient()
		body := map[string]interface{}{"url": args[0]}
		return handleResult(c.Post("/media/urlExists", body))
	},
}

var mediaResizeCmd = &cobra.Command{
	Use:   "resize",
	Short: "Resize an image for social media",
	Long: `Resize an image to fit social network requirements.

Examples:
  ayrshare media resize --url "https://example.com/img.jpg" --platform instagram
  ayrshare media resize --url "https://example.com/img.jpg" --width 1080 --height 1080`,
	RunE: func(cmd *cobra.Command, args []string) error {
		c := newClient()
		imgURL, _ := cmd.Flags().GetString("url")
		platform, _ := cmd.Flags().GetString("platform")
		width, _ := cmd.Flags().GetInt("width")
		height, _ := cmd.Flags().GetInt("height")
		watermark, _ := cmd.Flags().GetString("watermark")

		if imgURL == "" {
			return fmt.Errorf("--url is required")
		}

		body := buildMap(
			"imageUrl", imgURL,
			"platform", platform,
			"width", width,
			"height", height,
			"watermarkUrl", watermark,
		)

		return handleResult(c.Post("/media/resize", body))
	},
}

func init() {
	rootCmd.AddCommand(mediaCmd)
	mediaCmd.AddCommand(mediaUploadCmd, mediaListCmd, mediaUploadURLCmd, mediaVerifyCmd, mediaResizeCmd)

	uf := mediaUploadCmd.Flags()
	uf.String("name", "", "File name override")
	uf.String("description", "", "File description")

	uuf := mediaUploadURLCmd.Flags()
	uuf.String("content-type", "", "MIME type (e.g. video/mp4, image/png)")
	uuf.String("filename", "", "File name")

	rf := mediaResizeCmd.Flags()
	rf.String("url", "", "Image URL to resize")
	rf.String("platform", "", "Target platform for sizing")
	rf.Int("width", 0, "Target width in pixels")
	rf.Int("height", 0, "Target height in pixels")
	rf.String("watermark", "", "Watermark image URL")
}
