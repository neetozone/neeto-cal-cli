package commands

import (
	"net/url"

	"github.com/spf13/cobra"
)

var hostsCmd = &cobra.Command{
	Use:   "hosts",
	Short: "View meeting hosts",
}

var hostsListCmd = &cobra.Command{
	Use:   "list",
	Short: "List hosts",
	RunE: func(cmd *cobra.Command, args []string) error {
		c, err := getClient(cmd)
		if err != nil {
			return err
		}

		data, err := c.Get("/hosts", hostsListParams(cmd))
		if err != nil {
			return err
		}

		printList(data, "hosts", nil)
		return nil
	},
}

func hostsListParams(cmd *cobra.Command) url.Values {
	params := paginationParams(cmd)

	search, _ := cmd.Flags().GetString("search")
	if search != "" {
		params.Set("search", search)
	}

	emails, _ := cmd.Flags().GetString("emails")
	for _, email := range splitCSV(emails) {
		params.Add("emails[]", email)
	}

	return params
}

func init() {
	register(func(root *cobra.Command) { root.AddCommand(hostsCmd) })

	hostsCmd.AddCommand(hostsListCmd)
	addPaginationFlags(hostsListCmd)
	hostsListCmd.Flags().String("search", "", "Only hosts whose name or email contains this text")
	hostsListCmd.Flags().String("emails", "", "Comma-separated host emails to look up")
}
