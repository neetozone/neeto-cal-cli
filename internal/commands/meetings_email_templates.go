package commands

import (
	"fmt"

	"github.com/spf13/cobra"
)

var meetingsEmailTemplatesCmd = &cobra.Command{
	Use:   "email-templates",
	Short: "View a meeting's email templates",
}

var meetingsEmailTemplatesListCmd = &cobra.Command{
	Use:   "list <meeting-sid>",
	Short: "List a meeting's email templates",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		c, err := getClient(cmd)
		if err != nil {
			return err
		}

		data, err := c.Get(fmt.Sprintf("/meetings/%s/email-templates", args[0]), nil)
		if err != nil {
			return err
		}

		printList(data, "templates", nil)
		return nil
	},
}

func init() {
	meetingsCmd.AddCommand(meetingsEmailTemplatesCmd)

	meetingsEmailTemplatesCmd.AddCommand(meetingsEmailTemplatesListCmd)
}
