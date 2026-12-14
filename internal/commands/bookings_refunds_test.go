package commands

import (
	"reflect"
	"testing"

	"github.com/spf13/cobra"
)

func newBookingsRefundsCreateTestCmd() *cobra.Command {
	cmd := &cobra.Command{Use: "create"}
	cmd.Flags().Int("refund-percentage", 0, "")
	cmd.Flags().String("idempotency-key", "", "")
	return cmd
}

func TestBookingRefundCreateBody_SendsPercentageAndIdempotencyKey(t *testing.T) {
	cmd := newBookingsRefundsCreateTestCmd()
	setFlags(t, cmd, map[string]string{"refund-percentage": "50", "idempotency-key": "key-1"})

	body := bookingRefundCreateBody(cmd)

	want := map[string]interface{}{"refund_percentage": 50, "idempotency_key": "key-1"}
	if !reflect.DeepEqual(body, want) {
		t.Errorf("body = %v, want %v", body, want)
	}
}

func TestBookingRefundCreateBody_OmitsIdempotencyKeyWhenUnset(t *testing.T) {
	cmd := newBookingsRefundsCreateTestCmd()
	setFlags(t, cmd, map[string]string{"refund-percentage": "100"})

	body := bookingRefundCreateBody(cmd)

	want := map[string]interface{}{"refund_percentage": 100}
	if !reflect.DeepEqual(body, want) {
		t.Errorf("body = %v, want %v", body, want)
	}
}
