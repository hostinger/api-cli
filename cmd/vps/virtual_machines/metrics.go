package virtual_machines

import (
	"context"

	"github.com/hostinger/api-cli/api"
	"github.com/hostinger/api-cli/client"
	"github.com/hostinger/api-cli/output"
	"github.com/hostinger/api-cli/utils"
	"github.com/spf13/cobra"
)

var MetricsCmd = &cobra.Command{
	Use:     "metrics <virtual-machine-id>",
	Short:   "Get metrics",
	Long:    "Retrieve time-series usage metrics for a specified virtual machine for the requested trailing period.\n\nIt includes the following metrics:\n- CPU usage, including throttling\n- Memory usage\n- Disk usage\n- Bandwidth\n- Uptime\n- CPU limit\n\nUse this endpoint to monitor VPS performance and resource utilization over time.",
	Example: "  hostinger vps virtual-machines metrics 1268054 --period daily",
	ValidArgsFunction: utils.CompleteArgs(
		&utils.ArgSource{
			Value: "id",
			Fetch: func(ctx context.Context, args []string) ([]byte, int, error) {
				r, err := api.CompletionRequest().VPSGetVirtualMachinesV1WithResponse(ctx)
				if err != nil {
					return nil, 0, err
				}
				return r.Body, r.StatusCode(), nil
			},
		},
	),
	RunE: func(cmd *cobra.Command, args []string) error {
		args = utils.PromptedArgs(cmd, args)
		if err := utils.EnumCheck(cmd, "period", []string{"daily", "weekly", "monthly", "6months"}); err != nil {
			return err
		}
		params := metricsParams(cmd)
		call := func(ctx context.Context) ([]byte, int, error) {
			r, err := api.Request().VPSGetMetricsV2WithResponse(ctx, utils.StringToInt(args[0]), params)
			if err != nil {
				return nil, 0, err
			}
			return r.Body, r.StatusCode(), nil
		}
		respBody, status, err := call(cmd.Context())
		if err != nil {
			return err
		}
		return output.Format(cmd, respBody, status)
	},
}

func init() {
	utils.RegisterArgs(MetricsCmd, utils.IntArg("virtual-machine-id"))
	MetricsCmd.Flags().StringP("period", "", "", "Trailing time range: daily (5m resolution), weekly/monthly (1h), 6months (1d) (one of: daily, weekly, monthly, 6months)")
	MetricsCmd.MarkFlagRequired("period")
	MetricsCmd.RegisterFlagCompletionFunc("period", cobra.FixedCompletions([]cobra.Completion{"daily", "weekly", "monthly", "6months"}, cobra.ShellCompDirectiveNoFileComp))
}

func metricsParams(cmd *cobra.Command) *client.VPSGetMetricsV2Params {
	params := &client.VPSGetMetricsV2Params{}
	periodVal, _ := cmd.Flags().GetString("period")
	params.Period = client.VPSGetMetricsV2ParamsPeriod(periodVal)
	return params
}
