package cmd

import (
	"fmt"
	"net/url"
	"strings"

	"github.com/spf13/cobra"
)

var webhookActions = []string{"social", "scheduled", "feed", "messages", "batch", "accountActivity"}

var webhooksCmd = &cobra.Command{
	Use:   "webhooks",
	Short: "Manage webhooks for event notifications",
	Long: `Register and manage webhooks to receive real-time notifications when events occur
in your Ayrshare account. Webhooks push data to your endpoint when posts are published,
scheduled, or when other actions complete.

Available action types: social, scheduled, feed, messages, batch, accountActivity
  - social: Fired when a post is published to social platforms
  - scheduled: Fired when a scheduled post is sent
  - feed: Fired when feed items are processed
  - messages: Fired for direct message events
  - batch: Fired when batch operations complete
  - accountActivity: Fired for account-level events (e.g. connection changes)

Webhooks are inherited by User Profiles unless overridden. Use --profile-key to manage
webhooks for a specific profile.`,
}

var webhooksRegisterCmd = &cobra.Command{
	Use:   "register",
	Short: "Register a webhook for an event",
	Long: `Register a webhook endpoint to receive notifications for a specific action type.
When the event occurs, Ayrshare sends an HTTP POST to your URL with the event payload.

The URL must use HTTPS. Your endpoint should respond with 2xx to acknowledge receipt.

Examples:
  ayrshare webhooks register --url https://example.com/hook --action scheduled
  ayrshare webhooks register --url https://api.myapp.com/webhooks/social --action social
  ayrshare webhooks register --url https://example.com/hook --action accountActivity`,
	RunE: func(cmd *cobra.Command, args []string) error {
		c := newClient()
		webhookURL, _ := cmd.Flags().GetString("url")
		action, _ := cmd.Flags().GetString("action")

		if webhookURL == "" {
			return fmt.Errorf("--url is required")
		}
		if action == "" {
			return fmt.Errorf("--action is required")
		}

		u, err := url.Parse(webhookURL)
		if err != nil {
			return fmt.Errorf("invalid URL: %w", err)
		}
		if u.Scheme != "https" {
			return fmt.Errorf("URL must use HTTPS")
		}

		if !isValidWebhookAction(action) {
			return fmt.Errorf("invalid action %q; must be one of: %s", action, strings.Join(webhookActions, ", "))
		}

		body := buildMap("action", action, "url", webhookURL)
		return handleResult(c.Post("/hook/webhook", body))
	},
}

var webhooksListCmd = &cobra.Command{
	Use:   "list",
	Short: "List all registered webhooks",
	Long: `List all webhooks registered for the current profile. Returns each action type
and its configured callback URL. Use --profile-key to list webhooks for a specific
user profile.

Examples:
  ayrshare webhooks list
  ayrshare webhooks list --profile-key <key>`,
	RunE: func(cmd *cobra.Command, args []string) error {
		c := newClient()
		return handleResult(c.Get("/hook/webhook", nil))
	},
}

var webhooksUnregisterCmd = &cobra.Command{
	Use:   "unregister",
	Short: "Unregister a webhook",
	Long: `Remove the webhook associated with the given action type. After unregistering,
you will no longer receive notifications for that action.

Examples:
  ayrshare webhooks unregister --action scheduled
  ayrshare webhooks unregister --action social`,
	RunE: func(cmd *cobra.Command, args []string) error {
		c := newClient()
		action, _ := cmd.Flags().GetString("action")

		if action == "" {
			return fmt.Errorf("--action is required")
		}

		if !isValidWebhookAction(action) {
			return fmt.Errorf("invalid action %q; must be one of: %s", action, strings.Join(webhookActions, ", "))
		}

		body := buildMap("action", action)
		return handleResult(c.Delete("/hook/webhook", body))
	},
}

var webhooksHistoryCmd = &cobra.Command{
	Use:   "history",
	Short: "Get webhook delivery history",
	Long: `Retrieve recent webhook delivery history grouped by action type. Shows which
webhooks were sent, when, and their delivery status. Useful for debugging or
auditing webhook activity.

Action types in history: social, scheduled, messages, feed, batch, accountActivity

Examples:
  ayrshare webhooks history
  ayrshare webhooks history --profile-key <key>`,
	RunE: func(cmd *cobra.Command, args []string) error {
		c := newClient()
		return handleResult(c.Get("/hook/webhook/history", nil))
	},
}

func isValidWebhookAction(a string) bool {
	for _, valid := range webhookActions {
		if a == valid {
			return true
		}
	}
	return false
}

func init() {
	rootCmd.AddCommand(webhooksCmd)
	webhooksCmd.AddCommand(webhooksRegisterCmd, webhooksListCmd, webhooksUnregisterCmd, webhooksHistoryCmd)

	webhooksRegisterCmd.Flags().String("url", "", "Webhook endpoint URL (must use HTTPS)")
	webhooksRegisterCmd.Flags().String("action", "", "Action type: social, scheduled, feed, messages, batch, accountActivity")

	webhooksUnregisterCmd.Flags().String("action", "", "Action type to unregister")
}
