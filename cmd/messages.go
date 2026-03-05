package cmd

import (
	"fmt"
	"net/url"
	"strings"

	"github.com/spf13/cobra"
)

var messagesCmd = &cobra.Command{
	Use:   "messages",
	Short: "Manage direct messages on social platforms",
	Long: `Manage direct messages (DMs) on Facebook Messenger, Instagram, and X/Twitter.

The DM API supports retrieving conversations and messages, sending DMs, and
archiving or reactivating conversations. Requires the Messaging Add-On to be
enabled in the Ayrshare dashboard. Each User Profile has a monthly limit of
100 active conversations.`,
}

var messagesGetCmd = &cobra.Command{
	Use:   "get <platform>",
	Short: "Get messages or conversations",
	Long: `Retrieve DM conversations or messages for a platform.

Supported platforms: facebook, instagram, twitter.

Facebook and Instagram messages are available in real-time. X/Twitter has up to
a 3-minute delay. Requires the Messaging Add-On to be enabled.

Examples:
  ayrshare messages get instagram
  ayrshare messages get facebook --conversation-id abc123
  ayrshare messages get twitter --limit 20`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		platform := strings.ToLower(args[0])
		if !isValidMessagesPlatform(platform) {
			return fmt.Errorf("platform must be one of: facebook, instagram, twitter (got %q)", args[0])
		}

		c := newClient()
		q := url.Values{}
		if v, _ := cmd.Flags().GetString("conversation-id"); v != "" {
			q.Set("conversationId", v)
		}
		if v, _ := cmd.Flags().GetInt("limit"); v > 0 {
			q.Set("limit", fmt.Sprintf("%d", v))
		}
		return handleResult(c.Get("/messages/"+platform, q))
	},
}

var messagesSendCmd = &cobra.Command{
	Use:   "send <platform>",
	Short: "Send a direct message",
	Long: `Send a direct message to a recipient on the specified platform.

Supported platforms: facebook, instagram, twitter.

Facebook and Instagram support multiple media URLs. X/Twitter supports only one.
On Facebook and Instagram, the message can be empty if mediaUrls are provided.
On X/Twitter, at least one character is required in the message.

Examples:
  ayrshare messages send instagram --recipient-id 283j839222 --message "Hello!"
  ayrshare messages send facebook --recipient-id 123456 --message "Hi" --media-urls "https://example.com/img.jpg"
  ayrshare messages send twitter --recipient-id abc123 --message "Check this out"`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		platform := strings.ToLower(args[0])
		if !isValidMessagesPlatform(platform) {
			return fmt.Errorf("platform must be one of: facebook, instagram, twitter (got %q)", args[0])
		}

		c := newClient()
		recipientID, _ := cmd.Flags().GetString("recipient-id")
		message, _ := cmd.Flags().GetString("message")
		mediaURLs, _ := cmd.Flags().GetStringSlice("media-urls")

		if recipientID == "" {
			return fmt.Errorf("--recipient-id is required")
		}
		if platform == "twitter" && message == "" {
			return fmt.Errorf("X/Twitter requires at least one character in --message")
		}
		if (platform == "facebook" || platform == "instagram") && message == "" && len(mediaURLs) == 0 {
			return fmt.Errorf("either --message or --media-urls is required")
		}

		body := buildMap(
			"recipientId", recipientID,
			"message", message,
			"mediaUrls", mediaURLs,
		)

		return handleResult(c.Post("/messages/"+platform, body))
	},
}

var messagesUpdateCmd = &cobra.Command{
	Use:   "update",
	Short: "Update a conversation's status",
	Long: `Archive or reactivate a DM conversation.

Use "archived" to hide a conversation from the active list. Use "active" to
restore an archived conversation. Each User Profile has a monthly limit of 100
active conversations.

Examples:
  ayrshare messages update --conversation-id abc123 --status archived
  ayrshare messages update --conversation-id abc123 --status active`,
	RunE: func(cmd *cobra.Command, args []string) error {
		c := newClient()
		conversationID, _ := cmd.Flags().GetString("conversation-id")
		status, _ := cmd.Flags().GetString("status")

		if conversationID == "" {
			return fmt.Errorf("--conversation-id is required")
		}
		if status == "" {
			return fmt.Errorf("--status is required (active or archived)")
		}
		status = strings.ToLower(status)
		if status != "active" && status != "archived" {
			return fmt.Errorf("--status must be 'active' or 'archived' (got %q)", status)
		}

		body := buildMap(
			"conversationId", conversationID,
			"status", status,
		)

		return handleResult(c.Put("/messages", body))
	},
}

func isValidMessagesPlatform(p string) bool {
	switch p {
	case "facebook", "instagram", "twitter":
		return true
	default:
		return false
	}
}

func init() {
	rootCmd.AddCommand(messagesCmd)
	messagesCmd.AddCommand(messagesGetCmd, messagesSendCmd, messagesUpdateCmd)

	gf := messagesGetCmd.Flags()
	gf.String("conversation-id", "", "Get a specific conversation by ID")
	gf.Int("limit", 0, "Limit number of messages returned")

	sf := messagesSendCmd.Flags()
	sf.String("recipient-id", "", "ID of the recipient (required)")
	sf.String("message", "", "Text message to send")
	sf.StringSlice("media-urls", nil, "Media attachment URLs")

	uf := messagesUpdateCmd.Flags()
	uf.String("conversation-id", "", "Conversation ID to update (required)")
	uf.String("status", "", "New status: active or archived (required)")
}
