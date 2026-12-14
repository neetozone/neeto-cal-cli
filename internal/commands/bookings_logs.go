package commands

import (
	"fmt"
	"net/url"

	"github.com/spf13/cobra"
)

var bookingsActivitiesCmd = &cobra.Command{
	Use:   "activities",
	Short: "View a booking's activity history",
}

var bookingsActivitiesListCmd = newBookingLogListCmd("activities", "a booking's activities", "activities", bookingActivitiesParams)

func bookingActivitiesParams(cmd *cobra.Command) url.Values {
	params := paginationParams(cmd)

	keys, _ := cmd.Flags().GetString("keys")
	for _, key := range splitCSV(keys) {
		params.Add("keys[]", key)
	}

	return params
}

func newBookingLogListCmd(path, noun, resourceKey string, params func(*cobra.Command) url.Values) *cobra.Command {
	return &cobra.Command{
		Use:   "list <booking-id>",
		Short: "List " + noun,
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			c, err := getClient(cmd)
			if err != nil {
				return err
			}

			var query url.Values
			if params != nil {
				query = params(cmd)
			}

			data, err := c.Get(fmt.Sprintf("/bookings/%s/%s", args[0], path), query)
			if err != nil {
				return err
			}

			printList(data, resourceKey, nil)
			return nil
		},
	}
}

func addBookingLogCmd(use, noun, resourceKey string) {
	group := &cobra.Command{Use: use, Short: "View " + noun}
	group.AddCommand(newBookingLogListCmd(use, noun, resourceKey, nil))
	bookingsCmd.AddCommand(group)
}

func init() {
	bookingsCmd.AddCommand(bookingsActivitiesCmd)
	bookingsActivitiesCmd.AddCommand(bookingsActivitiesListCmd)
	addPaginationFlags(bookingsActivitiesListCmd)
	bookingsActivitiesListCmd.Flags().String("keys", "", "Comma-separated activity keys to keep, e.g. booking.rescheduled")

	addBookingLogCmd("emails", "emails sent for a booking", "emails")
	addBookingLogCmd("sms-messages", "SMS messages sent for a booking", "sms_messages")
	addBookingLogCmd("whatsapp-messages", "WhatsApp messages sent for a booking", "whatsapp_messages")
	addBookingLogCmd("webhook-deliveries", "webhook deliveries made for a booking", "deliveries")
}
