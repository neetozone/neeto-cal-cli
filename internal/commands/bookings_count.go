package commands

import (
	"net/url"

	"github.com/spf13/cobra"
)

var bookingsCountCmd = &cobra.Command{
	Use:   "count",
	Short: "Count bookings, optionally grouped",
	RunE: func(cmd *cobra.Command, args []string) error {
		c, err := getClient(cmd)
		if err != nil {
			return err
		}

		data, err := c.Get("/bookings/count", bookingsCountParams(cmd))
		if err != nil {
			return err
		}

		printResource(data, nil)
		return nil
	},
}

func bookingsCountParams(cmd *cobra.Command) url.Values {
	params := url.Values{}

	for flag, param := range map[string]string{
		"host-email":    "host_email",
		"client-email":  "client_email",
		"type":          "type",
		"search":        "search",
		"meeting-sid":   "meeting_sid",
		"meeting-name":  "meeting_name",
		"starts-after":  "starts_after",
		"starts-before": "starts_before",
		"ends-after":    "ends_after",
		"group-by":      "group_by",
		"period":        "period",
		"time-zone":     "time_zone",
	} {
		value, _ := cmd.Flags().GetString(flag)
		if value != "" {
			params.Set(param, value)
		}
	}

	statuses, _ := cmd.Flags().GetString("statuses")
	for _, status := range splitCSV(statuses) {
		params.Add("statuses[]", status)
	}

	return params
}

func init() {
	bookingsCmd.AddCommand(bookingsCountCmd)
	bookingsCountCmd.Flags().String("host-email", "", "Only bookings of this host; a booking counts for every host, co-hosts included")
	bookingsCountCmd.Flags().String("client-email", "", "Only bookings of this client")
	bookingsCountCmd.Flags().String("type", "", "Only bookings of this type (upcoming, past, cancelled, incomplete)")
	bookingsCountCmd.Flags().String("statuses", "", "Comma-separated booking statuses to count, e.g. confirmed,pending")
	bookingsCountCmd.Flags().String("search", "", "Search text, min 3 chars (client name/email/sid, meeting name, host name/email, form answers)")
	bookingsCountCmd.Flags().String("meeting-sid", "", "Only bookings of this meeting")
	bookingsCountCmd.Flags().String("meeting-name", "", "Only bookings of meetings whose name contains this text, deleted meetings included")
	bookingsCountCmd.Flags().String("starts-after", "", "Only bookings starting at or after this time (ISO 8601 datetime or YYYY-MM-DD)")
	bookingsCountCmd.Flags().String("starts-before", "", "Only bookings starting before this time (ISO 8601 datetime or YYYY-MM-DD)")
	bookingsCountCmd.Flags().String("ends-after", "", "Only bookings ending after this time (ISO 8601 datetime or YYYY-MM-DD)")
	bookingsCountCmd.Flags().String("group-by", "", "Split the count by status, type, host, meeting, day, week or month")
	bookingsCountCmd.Flags().String("period", "", "Named window such as today, this_week or last_month, used instead of --starts-after and --starts-before")
	bookingsCountCmd.Flags().String("time-zone", "", timeZoneUsage)
}
