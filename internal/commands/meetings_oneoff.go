package commands

import (
	"fmt"

	"github.com/spf13/cobra"
)

var meetingsOneOffLinkCmd = &cobra.Command{
	Use:   "one-off-link <meeting-sid>",
	Short: "Create a one-off link for a meeting",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		return createOneOffLink(cmd, args[0], map[string]any{})
	},
}

var meetingsOneOffLinksCreateCmd = &cobra.Command{
	Use:   "create <meeting-sid>",
	Short: "Create a one-off link for a meeting",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		return createOneOffLink(cmd, args[0], oneOffLinkCreateBody(cmd))
	},
}

func createOneOffLink(cmd *cobra.Command, meetingSid string, body map[string]any) error {
	c, err := getClient(cmd)
	if err != nil {
		return err
	}

	data, err := c.Post(fmt.Sprintf("/meetings/%s/one-off-links", meetingSid), body)
	if err != nil {
		return err
	}

	printActionResult(data, nil)
	return nil
}

func oneOffLinkCreateBody(cmd *cobra.Command) map[string]any {
	body := map[string]any{}
	if notes, _ := cmd.Flags().GetString("notes"); notes != "" {
		body["notes"] = notes
	}
	return body
}

func addOneOffLinkCreateFlags(cmd *cobra.Command) {
	cmd.Flags().String("notes", "", "Internal notes for the team, copied to the booking made through the link (plain text)")
}

func init() {
	meetingsOneOffLinkCmd.Deprecated = "use 'meetings one-off-links create' instead"
	meetingsOneOffLinkCmd.Hidden = true
	meetingsCmd.AddCommand(meetingsOneOffLinkCmd)
	meetingsOneOffLinksCmd.AddCommand(meetingsOneOffLinksCreateCmd)
	addOneOffLinkCreateFlags(meetingsOneOffLinksCreateCmd)
}
