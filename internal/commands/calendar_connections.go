package commands

import (
	"net/url"

	"github.com/spf13/cobra"
)

var calendarConnectionsCmd = &cobra.Command{
	Use:   "calendar-connections",
	Short: "View whether team members' calendars are connected",
}

var calendarConnectionsListCmd = &cobra.Command{
	Use:   "list",
	Short: "List the calendar connection status of team members",
	RunE: func(cmd *cobra.Command, args []string) error {
		c, err := getClient(cmd)
		if err != nil {
			return err
		}

		data, err := c.Get("/calendar-connections", calendarConnectionsListParams(cmd))
		if err != nil {
			return err
		}

		printList(data, "calendar_connections", nil)
		return nil
	},
}

func calendarConnectionsListParams(cmd *cobra.Command) url.Values {
	params := paginationParams(cmd)

	emails, _ := cmd.Flags().GetString("emails")
	for _, email := range splitCSV(emails) {
		params.Add("emails[]", email)
	}

	return params
}

func init() {
	register(func(root *cobra.Command) { root.AddCommand(calendarConnectionsCmd) })

	calendarConnectionsCmd.AddCommand(calendarConnectionsListCmd)
	addPaginationFlags(calendarConnectionsListCmd)
	calendarConnectionsListCmd.Flags().String("emails", "", "Comma-separated team member emails to look up")
}
