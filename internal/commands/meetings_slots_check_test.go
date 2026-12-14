package commands

import (
	"net/url"
	"reflect"
	"testing"

	"github.com/spf13/cobra"
)

func newMeetingsSlotsCheckTestCmd() *cobra.Command {
	cmd := &cobra.Command{Use: "check"}
	for _, flag := range []string{"date", "time", "time-zone", "add-on-service-ids"} {
		cmd.Flags().String(flag, "", "")
	}
	cmd.Flags().Int("duration", 0, "")
	return cmd
}

func TestMeetingSlotCheckParams_SendsEveryFlag(t *testing.T) {
	cmd := newMeetingsSlotsCheckTestCmd()
	setFlags(t, cmd, map[string]string{
		"date": "2026-10-19", "time": "02:30 PM", "time-zone": "America/New_York",
		"duration": "60", "add-on-service-ids": "a1, a2",
	})

	params := meetingSlotCheckParams(cmd)

	want := url.Values{
		"date": {"2026-10-19"}, "time": {"02:30 PM"}, "time_zone": {"America/New_York"},
		"duration": {"60"}, "add_on_service_ids[]": {"a1", "a2"},
	}
	if !reflect.DeepEqual(params, want) {
		t.Errorf("params = %v, want %v", params, want)
	}
}

func TestMeetingSlotCheckParams_OmitsOptionalFlagsWhenUnset(t *testing.T) {
	cmd := newMeetingsSlotsCheckTestCmd()
	setFlags(t, cmd, map[string]string{"date": "2026-10-19", "time": "14:30", "time-zone": "Asia/Kolkata"})

	params := meetingSlotCheckParams(cmd)

	want := url.Values{"date": {"2026-10-19"}, "time": {"14:30"}, "time_zone": {"Asia/Kolkata"}}
	if !reflect.DeepEqual(params, want) {
		t.Errorf("params = %v, want %v", params, want)
	}
}
