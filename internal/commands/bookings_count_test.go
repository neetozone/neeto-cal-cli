package commands

import (
	"net/url"
	"reflect"
	"testing"

	"github.com/spf13/cobra"
)

func newBookingsCountTestCmd() *cobra.Command {
	cmd := &cobra.Command{Use: "count"}
	for _, flag := range []string{
		"host-email", "client-email", "type", "statuses", "search", "meeting-sid", "meeting-name",
		"starts-after", "starts-before", "ends-after", "group-by", "period", "time-zone",
	} {
		cmd.Flags().String(flag, "", "")
	}
	return cmd
}

func TestBookingsCountParams_SendsEveryFlag(t *testing.T) {
	cmd := newBookingsCountTestCmd()
	setFlags(t, cmd, map[string]string{
		"host-email": "oliver@example.com", "client-email": "eve@example.com", "type": "past",
		"statuses": "confirmed, pending", "search": "acme", "meeting-sid": "m1", "meeting-name": "Demo",
		"starts-after": "2026-10-01", "starts-before": "2026-11-01", "ends-after": "2026-10-02",
		"group-by": "host", "period": "last_month", "time-zone": "Asia/Kolkata",
	})

	params := bookingsCountParams(cmd)

	want := url.Values{
		"host_email": {"oliver@example.com"}, "client_email": {"eve@example.com"}, "type": {"past"},
		"statuses[]": {"confirmed", "pending"}, "search": {"acme"}, "meeting_sid": {"m1"}, "meeting_name": {"Demo"},
		"starts_after": {"2026-10-01"}, "starts_before": {"2026-11-01"}, "ends_after": {"2026-10-02"},
		"group_by": {"host"}, "period": {"last_month"}, "time_zone": {"Asia/Kolkata"},
	}
	if !reflect.DeepEqual(params, want) {
		t.Errorf("params = %v, want %v", params, want)
	}
}

func TestBookingsCountParams_OmitsUnsetFlags(t *testing.T) {
	params := bookingsCountParams(newBookingsCountTestCmd())

	if len(params) != 0 {
		t.Errorf("params = %v, want empty", params)
	}
}
