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

	bookingFilterParams(cmd, params)
	setStringParams(cmd, params, "meeting-name", "ends-after", "group-by", "period", "time-zone")

	statuses, _ := cmd.Flags().GetString("statuses")
	for _, status := range splitCSV(statuses) {
		params.Add("statuses[]", status)
	}

	return params
}

func init() {
	bookingsCmd.AddCommand(bookingsCountCmd)
	addBookingFilterFlags(bookingsCountCmd)
	bookingsCountCmd.Flags().String("statuses", "", "Comma-separated booking statuses to count, e.g. confirmed,pending")
	bookingsCountCmd.Flags().String("meeting-name", "", "Only bookings of meetings whose name contains this text, deleted meetings included")
	bookingsCountCmd.Flags().String("ends-after", "", "Only bookings ending after this time (ISO 8601 datetime or YYYY-MM-DD)")
	bookingsCountCmd.Flags().String("group-by", "", "Split the count by status, type, host, meeting, day, week or month")
	bookingsCountCmd.Flags().String("period", "", "Named window such as today, this_week or last_month, used instead of --starts-after and --starts-before")
	bookingsCountCmd.Flags().String("time-zone", "", timeZoneUsage)
}
