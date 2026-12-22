package commands

import (
	"reflect"
	"testing"

	"github.com/spf13/cobra"
)

func TestSetCancellationSettingsParams_SendsOnlySetFlags(t *testing.T) {
	tests := map[string]struct {
		flags map[string]string
		want  map[string]any
	}{
		"none": {flags: map[string]string{}, want: map[string]any{}},
		"explicit false and zero": {
			flags: map[string]string{"client-cancellation-allowed": "false", "rescheduling-lead-time": "0"},
			want:  map[string]any{"client_cancellation_allowed": false, "rescheduling_lead_time": 0},
		},
		"all": {
			flags: map[string]string{
				"booking-modification-allowed": "true",
				"client-cancellation-allowed":  "true",
				"client-rescheduling-allowed":  "false",
				"cancellation-lead-time":       "1440",
				"rescheduling-lead-time":       "2880",
			},
			want: map[string]any{
				"booking_modification_allowed": true,
				"client_cancellation_allowed":  true,
				"client_rescheduling_allowed":  false,
				"cancellation_lead_time":       1440,
				"rescheduling_lead_time":       2880,
			},
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			cmd := &cobra.Command{Use: "update"}
			addCancellationSettingsFlags(cmd)
			setFlags(t, cmd, tt.flags)
			body := map[string]any{}

			setCancellationSettingsParams(cmd, body)

			if !reflect.DeepEqual(body, tt.want) {
				t.Errorf("body = %#v, want %#v", body, tt.want)
			}
		})
	}
}

func TestMeetingAndTemplateCommandsTakeCancellationSettings(t *testing.T) {
	for _, cmd := range []*cobra.Command{
		meetingsCreateCmd, meetingsUpdateCmd, meetingTemplatesCreateCmd, meetingTemplatesUpdateCmd,
	} {
		if cmd.Flags().Lookup("cancellation-lead-time") == nil {
			t.Errorf("%s has no --cancellation-lead-time", cmd.CommandPath())
		}
	}
}
