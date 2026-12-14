package commands

import (
	"net/url"
	"reflect"
	"testing"

	"github.com/spf13/cobra"
)

func TestReportsRevenueParams_SendsEveryFlag(t *testing.T) {
	cmd := &cobra.Command{Use: "revenue"}
	for _, flag := range []string{"period", "time-zone", "start-date", "end-date", "group-by", "meeting-name", "package-name"} {
		cmd.Flags().String(flag, "", "")
	}
	setFlags(t, cmd, map[string]string{
		"period": "last_month", "time-zone": "Asia/Kolkata", "start-date": "2026-09-01", "end-date": "2026-09-30",
		"group-by": "meeting", "meeting-name": "Demo", "package-name": "Starter",
	})

	params := reportsRevenueParams(cmd)

	want := url.Values{
		"period": {"last_month"}, "time_zone": {"Asia/Kolkata"}, "start_date": {"2026-09-01"}, "end_date": {"2026-09-30"},
		"group_by": {"meeting"}, "meeting_name": {"Demo"}, "package_name": {"Starter"},
	}
	if !reflect.DeepEqual(params, want) {
		t.Errorf("params = %v, want %v", params, want)
	}
}
