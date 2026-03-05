package cmd

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"
)

var scheduleCmd = &cobra.Command{
	Use:   "schedule",
	Short: "Manage auto-post schedules",
	Long: `Create and manage auto-post schedules with predefined posting times.

Auto scheduling is separate from the --schedule flag on "post create". Instead
of picking a specific date, you define recurring time slots (e.g. 9am and 6pm)
and posts are queued into the next available slot.

Use "post create" with --body '{"autoSchedule":{"schedule":true,"title":"My Schedule"}}'
to publish using a named schedule.`,
}

var scheduleSetCmd = &cobra.Command{
	Use:   "set",
	Short: "Set up an auto-post schedule",
	Long: `Create or update an auto-post schedule with specific posting times.

Examples:
  ayrshare schedule set --times "13:05Z,20:14Z"
  ayrshare schedule set --times "09:00Z,18:00Z" --title "My Schedule" --days "1,3,5"
  ayrshare schedule set --start-date "2026-07-08T12:30:00Z" --title "Campaign"`,
	RunE: func(cmd *cobra.Command, args []string) error {
		c := newClient()
		times, _ := cmd.Flags().GetString("times")
		title, _ := cmd.Flags().GetString("title")
		startDate, _ := cmd.Flags().GetString("start-date")
		days, _ := cmd.Flags().GetString("days")
		excludeDates, _ := cmd.Flags().GetString("exclude-dates")

		body := map[string]interface{}{}

		if times != "" {
			body["schedule"] = strings.Split(times, ",")
		}
		if title != "" {
			body["title"] = title
		}
		if startDate != "" {
			body["setStartDate"] = startDate
		}
		if days != "" {
			dayParts := strings.Split(days, ",")
			daysOfWeek := make([]int, 0, len(dayParts))
			for _, d := range dayParts {
				d = strings.TrimSpace(d)
				if d != "" {
					var n int
					_, err := fmt.Sscanf(d, "%d", &n)
					if err != nil {
						return fmt.Errorf("invalid day %q: %w", d, err)
					}
					daysOfWeek = append(daysOfWeek, n)
				}
			}
			body["daysOfWeek"] = daysOfWeek
		}
		if excludeDates != "" {
			body["excludeDates"] = strings.Split(excludeDates, ",")
		}

		return handleResult(c.Post("/auto-schedule", body))
	},
}

var scheduleListCmd = &cobra.Command{
	Use:   "list",
	Short: "List active auto schedules",
	Long: `List all active auto-post schedules, including their titles, posting times,
and the last scheduled date.

Examples:
  ayrshare schedule list`,
	RunE: func(cmd *cobra.Command, args []string) error {
		c := newClient()
		return handleResult(c.Get("/auto-schedule/list", nil))
	},
}

var schedulePendingCmd = &cobra.Command{
	Use:   "pending",
	Short: "Get pending auto-scheduled posts",
	Long: `Retrieve all auto-scheduled posts that haven't been published yet.

These are posts created with autoSchedule enabled that are waiting for
their scheduled time.

Examples:
  ayrshare schedule pending`,
	RunE: func(cmd *cobra.Command, args []string) error {
		c := newClient()
		return handleResult(c.Get("/auto-schedule/pending", nil))
	},
}

var scheduleDeleteCmd = &cobra.Command{
	Use:   "delete",
	Short: "Delete an auto schedule",
	Long: `Delete a schedule by title, or reset its start date.

Examples:
  ayrshare schedule delete --title "My Schedule"
  ayrshare schedule delete --reset-date`,
	RunE: func(cmd *cobra.Command, args []string) error {
		c := newClient()
		title, _ := cmd.Flags().GetString("title")
		resetDate, _ := cmd.Flags().GetBool("reset-date")

		body := map[string]interface{}{}
		if title != "" {
			body["title"] = title
		}
		if resetDate {
			body["deleteLastScheduleDate"] = true
		}

		return handleResult(c.Delete("/auto-schedule/delete", body))
	},
}

func init() {
	rootCmd.AddCommand(scheduleCmd)
	scheduleCmd.AddCommand(scheduleSetCmd, scheduleListCmd, schedulePendingCmd, scheduleDeleteCmd)

	sf := scheduleSetCmd.Flags()
	sf.String("times", "", "Comma-separated UTC times (e.g. 13:05Z,20:14Z)")
	sf.String("title", "", "Schedule title")
	sf.String("start-date", "", "Start date (ISO-8601 UTC)")
	sf.String("days", "", "Days of week 0-6, Sunday=0 (e.g. 1,3,5)")
	sf.String("exclude-dates", "", "Comma-separated dates to exclude (e.g. 2026-01-01)")

	df := scheduleDeleteCmd.Flags()
	df.String("title", "", "Schedule title to delete")
	df.Bool("reset-date", false, "Reset the schedule start date to now")
}
