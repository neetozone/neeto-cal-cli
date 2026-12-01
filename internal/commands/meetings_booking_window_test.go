package commands

import (
	"reflect"
	"testing"

	"github.com/spf13/cobra"
)

func TestSetBookingWindowParams_SendsSetFlags(t *testing.T) {
	cmd := &cobra.Command{Use: "update"}
	addBookingWindowFlags(cmd)
	setFlags(t, cmd, map[string]string{
		"lead-time":                  "2880",
		"lead-time-in-business-days": "true",
		"schedulable-range-type":     "date_range",
		"start-date":                 "2026-12-03",
		"end-date":                   "2026-12-21",
	})
	body := map[string]any{}

	setBookingWindowParams(cmd, body)

	want := map[string]any{
		"lead_time":                     2880,
		"is_lead_time_in_business_days": true,
		"schedulable_range_type":        "date_range",
		"start_date":                    "2026-12-03",
		"end_date":                      "2026-12-21",
	}
	if !reflect.DeepEqual(body, want) {
		t.Errorf("body = %#v, want %#v", body, want)
	}
}

func TestSetBookingWindowParams_SendsExplicitFalseAndZero(t *testing.T) {
	cmd := &cobra.Command{Use: "update"}
	addBookingWindowFlags(cmd)
	setFlags(t, cmd, map[string]string{"lead-time-in-business-days": "false", "schedulable-days": "0"})
	body := map[string]any{}

	setBookingWindowParams(cmd, body)

	want := map[string]any{"is_lead_time_in_business_days": false, "number_of_schedulable_days_into_the_future": 0}
	if !reflect.DeepEqual(body, want) {
		t.Errorf("body = %#v, want %#v", body, want)
	}
}

func TestSetBookingWindowParams_OmitsUnsetFlags(t *testing.T) {
	cmd := &cobra.Command{Use: "update"}
	addBookingWindowFlags(cmd)
	body := map[string]any{}

	setBookingWindowParams(cmd, body)

	if len(body) != 0 {
		t.Errorf("body = %#v, want empty", body)
	}
}
