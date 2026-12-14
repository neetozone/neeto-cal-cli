package commands

import (
	"net/url"

	"github.com/spf13/cobra"
)

var reportsCmd = &cobra.Command{
	Use:   "reports",
	Short: "View revenue reports",
}

var reportsRevenueCmd = &cobra.Command{
	Use:   "revenue",
	Short: "Show revenue, refunds and paid bookings for a period",
	RunE: func(cmd *cobra.Command, args []string) error {
		c, err := getClient(cmd)
		if err != nil {
			return err
		}

		data, err := c.Get("/reports/revenue", reportsRevenueParams(cmd))
		if err != nil {
			return err
		}

		printResource(data, nil)
		return nil
	},
}

func reportsRevenueParams(cmd *cobra.Command) url.Values {
	params := url.Values{}

	for flag, param := range map[string]string{
		"period":       "period",
		"time-zone":    "time_zone",
		"start-date":   "start_date",
		"end-date":     "end_date",
		"group-by":     "group_by",
		"meeting-name": "meeting_name",
		"package-name": "package_name",
	} {
		value, _ := cmd.Flags().GetString(flag)
		if value != "" {
			params.Set(param, value)
		}
	}

	return params
}

func init() {
	register(func(root *cobra.Command) { root.AddCommand(reportsCmd) })

	reportsCmd.AddCommand(reportsRevenueCmd)
	reportsRevenueCmd.Flags().String("period", "", "Named window such as this_month or last_month (default: last 30 days)")
	reportsRevenueCmd.Flags().String("time-zone", "", timeZoneUsage)
	reportsRevenueCmd.Flags().String("start-date", "", "First day of the report (YYYY-MM-DD)")
	reportsRevenueCmd.Flags().String("end-date", "", "Last day of the report (YYYY-MM-DD)")
	reportsRevenueCmd.Flags().String("group-by", "", "Split the report by overall, host, meeting, client or package (default: overall)")
	reportsRevenueCmd.Flags().String("meeting-name", "", "Only revenue of meetings whose name contains this text")
	reportsRevenueCmd.Flags().String("package-name", "", "Only revenue of packages whose name contains this text")
}
