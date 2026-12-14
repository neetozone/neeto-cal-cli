package commands

import "github.com/spf13/cobra"

var whatsappUsageCmd = &cobra.Command{
	Use:   "whatsapp-usage",
	Short: "View WhatsApp message usage",
}

var whatsappUsageShowCmd = &cobra.Command{
	Use:   "show",
	Short: "Show WhatsApp message balance, monthly usage and purchased packs",
	RunE: func(cmd *cobra.Command, args []string) error {
		c, err := getClient(cmd)
		if err != nil {
			return err
		}

		data, err := c.Get("/whatsapp-usage", nil)
		if err != nil {
			return err
		}

		printResource(data, nil)
		return nil
	},
}

func init() {
	register(func(root *cobra.Command) { root.AddCommand(whatsappUsageCmd) })

	whatsappUsageCmd.AddCommand(whatsappUsageShowCmd)
}
