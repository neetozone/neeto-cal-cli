package commands

import (
	"net/url"
	"reflect"
	"testing"

	"github.com/spf13/cobra"
)

func TestBookingActivitiesParams_SendsKeysAndPagination(t *testing.T) {
	cmd := &cobra.Command{Use: "list"}
	addPaginationFlags(cmd)
	cmd.Flags().String("keys", "", "")
	setFlags(t, cmd, map[string]string{"keys": "booking.rescheduled, booking.cancelled", "page": "2", "page-size": "10"})

	params := bookingActivitiesParams(cmd)

	want := url.Values{"keys[]": {"booking.rescheduled", "booking.cancelled"}, "page": {"2"}, "page_number": {"2"}, "page_size": {"10"}}
	if !reflect.DeepEqual(params, want) {
		t.Errorf("params = %v, want %v", params, want)
	}
}
