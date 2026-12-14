package commands

import (
	"fmt"
	"net/url"

	"github.com/spf13/cobra"
)

var meetingsSlotsCheckCmd = &cobra.Command{
	Use:   "check <meeting-sid>",
	Short: "Check whether a meeting can be booked at a time",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		c, err := getClient(cmd)
		if err != nil {
			return err
		}

		data, err := c.Get(fmt.Sprintf("/meetings/%s/slots/check", args[0]), meetingSlotCheckParams(cmd))
		if err != nil {
			return err
		}

		printResource(data, nil)
		return nil
	},
}

func meetingSlotCheckParams(cmd *cobra.Command) url.Values {
	date, _ := cmd.Flags().GetString("date")
	slotTime, _ := cmd.Flags().GetString("time")
	timeZone, _ := cmd.Flags().GetString("time-zone")

	params := url.Values{}
	params.Set("date", date)
	params.Set("time", slotTime)
	if timeZone != "" {
		params.Set("time_zone", timeZone)
	}

	duration, _ := cmd.Flags().GetInt("duration")
	if duration > 0 {
		params.Set("duration", fmt.Sprintf("%d", duration))
	}

	addOnServiceIDs, _ := cmd.Flags().GetString("add-on-service-ids")
	for _, id := range splitCSV(addOnServiceIDs) {
		params.Add("add_on_service_ids[]", id)
	}

	return params
}

func init() {
	meetingsSlotsCmd.AddCommand(meetingsSlotsCheckCmd)

	meetingsSlotsCheckCmd.Flags().String("date", "", "Date to check (YYYY-MM-DD)")
	meetingsSlotsCheckCmd.Flags().String("time", "", "Start time to check (HH:MM or HH:MM AM/PM)")
	meetingsSlotsCheckCmd.Flags().String("time-zone", "", timeZoneUsage)
	meetingsSlotsCheckCmd.Flags().Int("duration", 0, "Slot length in minutes; must be one of the meeting's durations")
	meetingsSlotsCheckCmd.Flags().String("add-on-service-ids", "", "Comma-separated add-on service IDs whose time is added to the slot")

	markFlagsRequired(meetingsSlotsCheckCmd, "date", "time")
}
