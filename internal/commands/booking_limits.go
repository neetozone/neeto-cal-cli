package commands

import (
	"errors"
	"fmt"
	"net/url"

	"github.com/spf13/cobra"
)

const bookingLimitsJSONHelp = `Path to a JSON file like {"booking_limits": [{"period": "week", "limit": 10}, {"period": "day", "limits_by_weekday": [{"days": ["Monday"], "limit": 2}]}]}`

var bookingLimitsCmd = &cobra.Command{
	Use:   "booking-limits",
	Short: "Show and change a team member's booking limits",
}

var bookingLimitsShowCmd = &cobra.Command{
	Use:   "show",
	Short: "Show a team member's booking limits",
	RunE: func(cmd *cobra.Command, args []string) error {
		c, err := getClient(cmd)
		if err != nil {
			return err
		}

		params := url.Values{}
		if email, _ := cmd.Flags().GetString("email"); email != "" {
			params.Set("email", email)
		}

		data, err := c.Get("/booking-limits", params)
		if err != nil {
			return err
		}

		printResource(data, nil)
		return nil
	},
}

var bookingLimitsUpdateCmd = &cobra.Command{
	Use:   "update",
	Short: "Replace a team member's booking limits",
	RunE: func(cmd *cobra.Command, args []string) error {
		body, err := bookingLimitsBody(cmd)
		if err != nil {
			return err
		}
		if email, _ := cmd.Flags().GetString("email"); email != "" {
			body["email"] = email
		}

		c, err := getClient(cmd)
		if err != nil {
			return err
		}

		data, err := c.Put("/booking-limits", body)
		if err != nil {
			return err
		}

		printActionResult(data, nil)
		return nil
	},
}

var meetingsBookingLimitsCmd = &cobra.Command{
	Use:   "booking-limits",
	Short: "Show and change a meeting's booking limits",
}

var meetingsBookingLimitsShowCmd = &cobra.Command{
	Use:   "show <meeting-sid>",
	Short: "Show a meeting's booking limits",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		c, err := getClient(cmd)
		if err != nil {
			return err
		}

		data, err := c.Get(fmt.Sprintf("/meetings/%s/booking-limits", args[0]), nil)
		if err != nil {
			return err
		}

		printResource(data, nil)
		return nil
	},
}

var meetingsBookingLimitsUpdateCmd = &cobra.Command{
	Use:   "update <meeting-sid>",
	Short: "Replace a meeting's booking limits",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		body, err := bookingLimitsBody(cmd)
		if err != nil {
			return err
		}

		c, err := getClient(cmd)
		if err != nil {
			return err
		}

		data, err := c.Put(fmt.Sprintf("/meetings/%s/booking-limits", args[0]), body)
		if err != nil {
			return err
		}

		printActionResult(data, nil)
		return nil
	},
}

func bookingLimitsBody(cmd *cobra.Command) (map[string]any, error) {
	clear, _ := cmd.Flags().GetBool("clear")
	jsonFile, _ := cmd.Flags().GetString("json-file")

	switch {
	case clear && jsonFile != "":
		return nil, errors.New("pass either --json-file or --clear, not both")
	case clear:
		return map[string]any{"booking_limits": []any{}}, nil
	case jsonFile == "":
		return nil, errors.New("pass --json-file with the new limits, or --clear to remove them all")
	}

	body, err := readJSONFile(jsonFile)
	if err != nil {
		return nil, err
	}
	if _, ok := body["booking_limits"].([]any); !ok {
		return nil, errors.New(`the JSON file needs a "booking_limits" list`)
	}
	return body, nil
}

func addBookingLimitsUpdateFlags(cmd *cobra.Command) {
	cmd.Flags().String("json-file", "", bookingLimitsJSONHelp)
	cmd.Flags().Bool("clear", false, "Remove all booking limits")
}

func init() {
	register(func(root *cobra.Command) { root.AddCommand(bookingLimitsCmd) })

	bookingLimitsCmd.AddCommand(bookingLimitsShowCmd)
	bookingLimitsShowCmd.Flags().String("email", "", "Team member's email; defaults to you when logged in")

	bookingLimitsCmd.AddCommand(bookingLimitsUpdateCmd)
	bookingLimitsUpdateCmd.Flags().String("email", "", "Team member's email; defaults to you when logged in")
	addBookingLimitsUpdateFlags(bookingLimitsUpdateCmd)

	meetingsCmd.AddCommand(meetingsBookingLimitsCmd)
	meetingsBookingLimitsCmd.AddCommand(meetingsBookingLimitsShowCmd)
	meetingsBookingLimitsCmd.AddCommand(meetingsBookingLimitsUpdateCmd)
	addBookingLimitsUpdateFlags(meetingsBookingLimitsUpdateCmd)
}
