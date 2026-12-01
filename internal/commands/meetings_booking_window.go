package commands

import "github.com/spf13/cobra"

func addBookingWindowFlags(cmd *cobra.Command) {
	cmd.Flags().Int("lead-time", 0, "Minimum notice before a booking, in minutes")
	cmd.Flags().Bool("lead-time-in-business-days", false, "Count the lead time in business days; the lead time must be whole days (a multiple of 1440)")
	cmd.Flags().String("schedulable-range-type", "", "How far ahead clients can book: indefinite, number_of_days_into_the_future, number_of_business_days_into_the_future or date_range")
	cmd.Flags().Int("schedulable-days", 0, "Days into the future clients can book, with --schedulable-range-type number_of_days_into_the_future")
	cmd.Flags().Int("schedulable-business-days", 0, "Business days into the future clients can book, with --schedulable-range-type number_of_business_days_into_the_future")
	cmd.Flags().String("start-date", "", "First bookable date (YYYY-MM-DD), with --schedulable-range-type date_range")
	cmd.Flags().String("end-date", "", "Last bookable date (YYYY-MM-DD), with --schedulable-range-type date_range")
}

func setBookingWindowParams(cmd *cobra.Command, body map[string]any) {
	for flag, key := range map[string]string{
		"lead-time":                 "lead_time",
		"schedulable-days":          "number_of_schedulable_days_into_the_future",
		"schedulable-business-days": "number_of_schedulable_business_days_into_the_future",
	} {
		if cmd.Flags().Changed(flag) {
			value, _ := cmd.Flags().GetInt(flag)
			body[key] = value
		}
	}

	for flag, key := range map[string]string{
		"schedulable-range-type": "schedulable_range_type",
		"start-date":             "start_date",
		"end-date":               "end_date",
	} {
		if cmd.Flags().Changed(flag) {
			value, _ := cmd.Flags().GetString(flag)
			body[key] = value
		}
	}

	if cmd.Flags().Changed("lead-time-in-business-days") {
		value, _ := cmd.Flags().GetBool("lead-time-in-business-days")
		body["is_lead_time_in_business_days"] = value
	}
}
