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

var bookingsActivitiesListCmd = &cobra.Command{
	Use:   "list <booking-id>",
	Short: "List a booking's activities",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		c, err := getClient(cmd)
		if err != nil {
			return err
		}

		data, err := c.Get(fmt.Sprintf("/bookings/%s/activities", args[0]), bookingActivitiesParams(cmd))
		if err != nil {
			return err
		}

		printList(data, "activities", nil)
		return nil
	},
}

func bookingActivitiesParams(cmd *cobra.Command) url.Values {
	params := paginationParams(cmd)

	keys, _ := cmd.Flags().GetString("keys")
	for _, key := range splitCSV(keys) {
		params.Add("keys[]", key)
	}

	return params
}

func addBookingLogCmd(use, noun, path, resourceKey string) {
	group := &cobra.Command{Use: use, Short: "View " + noun}

	list := &cobra.Command{
		Use:   "list <booking-id>",
		Short: "List " + noun,
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			c, err := getClient(cmd)
			if err != nil {
				return err
			}

			data, err := c.Get(fmt.Sprintf("/bookings/%s/%s", args[0], path), nil)
			if err != nil {
				return err
			}

			printList(data, resourceKey, nil)
			return nil
		},
	}

	group.AddCommand(list)
	bookingsCmd.AddCommand(group)
}

func init() {
	bookingsCmd.AddCommand(bookingsActivitiesCmd)
	bookingsActivitiesCmd.AddCommand(bookingsActivitiesListCmd)
	addPaginationFlags(bookingsActivitiesListCmd)
	bookingsActivitiesListCmd.Flags().String("keys", "", "Comma-separated activity keys to keep, e.g. booking.rescheduled")

	addBookingLogCmd("emails", "emails sent for a booking", "emails", "emails")
	addBookingLogCmd("sms-messages", "SMS messages sent for a booking", "sms-messages", "sms_messages")
	addBookingLogCmd("whatsapp-messages", "WhatsApp messages sent for a booking", "whatsapp-messages", "whatsapp_messages")
	addBookingLogCmd("webhook-deliveries", "webhook deliveries made for a booking", "webhook-deliveries", "deliveries")
}
