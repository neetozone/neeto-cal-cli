package commands

import (
	"encoding/json/jsontext"
	json "encoding/json/v2"
	"errors"
	"fmt"
	"net/url"
	"strings"

	"github.com/neetozone/neeto-cli-commons/v2/output"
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

		printBookingLimits(data, printResource)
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

		printBookingLimits(data, printActionResult)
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

		printBookingLimits(data, printResource)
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

		printBookingLimits(data, printActionResult)
		return nil
	},
}

func bookingLimitsBody(cmd *cobra.Command) (map[string]any, error) {
	clearAll, _ := cmd.Flags().GetBool("clear")
	jsonFile, _ := cmd.Flags().GetString("json-file")

	switch {
	case clearAll && jsonFile != "":
		return nil, errors.New("pass either --json-file or --clear, not both")
	case clearAll:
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

// The terminal table drops nested lists, so weekday limits are shown as text there.
func printBookingLimits(data jsontext.Value, printer func(jsontext.Value, []output.Breadcrumb)) {
	if !app.Printer.Toon && !app.Printer.UseJSON() {
		data = readableBookingLimits(data)
	}
	printer(data, nil)
}

func readableBookingLimits(data jsontext.Value) jsontext.Value {
	var body map[string]any
	if err := json.Unmarshal(data, &body); err != nil {
		return data
	}
	limits, ok := body["booking_limits"].([]any)
	if !ok {
		return data
	}

	for _, limit := range limits {
		row, ok := limit.(map[string]any)
		if !ok {
			continue
		}
		weekdayRows, _ := row["limits_by_weekday"].([]any)
		parts := make([]string, 0, len(weekdayRows))
		for _, weekdayRow := range weekdayRows {
			weekday, _ := weekdayRow.(map[string]any)
			days, _ := weekday["days"].([]any)
			names := make([]string, 0, len(days))
			for _, day := range days {
				names = append(names, fmt.Sprint(day))
			}
			parts = append(parts, fmt.Sprintf("%s: %v", strings.Join(names, ", "), weekday["limit"]))
		}
		row["limits_by_weekday"] = strings.Join(parts, "; ")
	}

	readable, err := json.Marshal(body)
	if err != nil {
		return data
	}
	return readable
}

func addBookingLimitsUpdateFlags(cmd *cobra.Command) {
	cmd.Flags().String("json-file", "", bookingLimitsJSONHelp)
	cmd.Flags().Bool("clear", false, "Remove all booking limits")
}

func init() {
	register(func(root *cobra.Command) { root.AddCommand(bookingLimitsCmd) })

	bookingLimitsCmd.AddCommand(bookingLimitsShowCmd)
	bookingLimitsShowCmd.Flags().String("email", "", "Team member's email; defaults to you")

	bookingLimitsCmd.AddCommand(bookingLimitsUpdateCmd)
	bookingLimitsUpdateCmd.Flags().String("email", "", "Team member's email; defaults to you")
	addBookingLimitsUpdateFlags(bookingLimitsUpdateCmd)

	meetingsCmd.AddCommand(meetingsBookingLimitsCmd)
	meetingsBookingLimitsCmd.AddCommand(meetingsBookingLimitsShowCmd)
	meetingsBookingLimitsCmd.AddCommand(meetingsBookingLimitsUpdateCmd)
	addBookingLimitsUpdateFlags(meetingsBookingLimitsUpdateCmd)
}
