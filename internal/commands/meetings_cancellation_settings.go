package commands

import "github.com/spf13/cobra"

func addCancellationSettingsFlags(cmd *cobra.Command) {
	cmd.Flags().Bool("booking-modification-allowed", false, "Let clients cancel or reschedule their own booking; pass =false to stop both")
	cmd.Flags().Bool("client-cancellation-allowed", false, "Let clients cancel their own booking, when booking modification is allowed; pass =false to stop it")
	cmd.Flags().Bool("client-rescheduling-allowed", false, "Let clients reschedule their own booking, when booking modification is allowed; pass =false to stop it")
	cmd.Flags().Int("cancellation-lead-time", 0, "Cutoff for clients to cancel, in minutes before the start")
	cmd.Flags().Int("rescheduling-lead-time", 0, "Cutoff for clients to reschedule, in minutes before the start")
}

func setCancellationSettingsParams(cmd *cobra.Command, body map[string]any) {
	for flag, key := range map[string]string{
		"booking-modification-allowed": "booking_modification_allowed",
		"client-cancellation-allowed":  "client_cancellation_allowed",
		"client-rescheduling-allowed":  "client_rescheduling_allowed",
	} {
		if cmd.Flags().Changed(flag) {
			value, _ := cmd.Flags().GetBool(flag)
			body[key] = value
		}
	}

	for flag, key := range map[string]string{
		"cancellation-lead-time": "cancellation_lead_time",
		"rescheduling-lead-time": "rescheduling_lead_time",
	} {
		if cmd.Flags().Changed(flag) {
			value, _ := cmd.Flags().GetInt(flag)
			body[key] = value
		}
	}
}
