package commands

import (
	"fmt"

	"github.com/spf13/cobra"
)

var bookingsRefundsCmd = &cobra.Command{
	Use:   "refunds",
	Short: "Refund booking payments",
}

var bookingsRefundsCreateCmd = &cobra.Command{
	Use:   "create <booking-id>",
	Short: "Refund a booking's payment",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		c, err := getClient(cmd)
		if err != nil {
			return err
		}

		data, err := c.Post(fmt.Sprintf("/bookings/%s/refunds", args[0]), bookingRefundCreateBody(cmd))
		if err != nil {
			return err
		}

		printActionResult(data, nil)
		return nil
	},
}

func bookingRefundCreateBody(cmd *cobra.Command) map[string]interface{} {
	refundPercentage, _ := cmd.Flags().GetInt("refund-percentage")

	body := map[string]interface{}{
		"refund_percentage": refundPercentage,
	}

	idempotencyKey, _ := cmd.Flags().GetString("idempotency-key")
	if idempotencyKey != "" {
		body["idempotency_key"] = idempotencyKey
	}

	return body
}

func init() {
	bookingsCmd.AddCommand(bookingsRefundsCmd)

	bookingsRefundsCmd.AddCommand(bookingsRefundsCreateCmd)
	bookingsRefundsCreateCmd.Flags().Int("refund-percentage", 0, "Percentage of the payment to refund (1-100)")
	bookingsRefundsCreateCmd.Flags().String("idempotency-key", "", "Key that makes a retried request return the same refund (max 255 characters)")
	markFlagsRequired(bookingsRefundsCreateCmd, "refund-percentage")
}
