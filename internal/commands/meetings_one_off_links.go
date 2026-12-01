package commands

import (
	"fmt"

	"github.com/spf13/cobra"
)

var meetingsOneOffLinksCmd = &cobra.Command{
	Use:   "one-off-links",
	Short: "Create, list and close a meeting's one-off links",
}

var meetingsOneOffLinksListCmd = &cobra.Command{
	Use:   "list <meeting-sid>",
	Short: "List one-off links, newest first",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		c, err := getClient(cmd)
		if err != nil {
			return err
		}

		params := paginationParams(cmd)
		if status, _ := cmd.Flags().GetString("status"); status != "" {
			params.Set("status", status)
		}

		data, err := c.Get(fmt.Sprintf("/meetings/%s/one-off-links", args[0]), params)
		if err != nil {
			return err
		}

		printList(data, "one_off_links", nil)
		return nil
	},
}

var meetingsOneOffLinksDeleteCmd = &cobra.Command{
	Use:   "delete <meeting-sid> <slug>",
	Short: "Close an unused one-off link so it can no longer be booked",
	Args:  cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		c, err := getClient(cmd)
		if err != nil {
			return err
		}

		data, err := c.DeleteWithBody(fmt.Sprintf("/meetings/%s/one-off-links/%s", args[0], args[1]), nil)
		if err != nil {
			return err
		}

		printActionResult(data, nil)
		return nil
	},
}

func init() {
	meetingsCmd.AddCommand(meetingsOneOffLinksCmd)

	meetingsOneOffLinksCmd.AddCommand(meetingsOneOffLinksListCmd)
	meetingsOneOffLinksListCmd.Flags().String("status", "", "active (default, not yet booked), used (booked) or all, including closed links")
	addPaginationFlags(meetingsOneOffLinksListCmd)

	meetingsOneOffLinksCmd.AddCommand(meetingsOneOffLinksDeleteCmd)
}
