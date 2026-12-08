package virtual_machines

import (
	"context"

	"github.com/google/uuid"
	"github.com/hostinger/api-cli/api"
	"github.com/hostinger/api-cli/client"
	"github.com/hostinger/api-cli/output"
	"github.com/hostinger/api-cli/utils"
	"github.com/spf13/cobra"
)

var MetricsCmd = &cobra.Command{
	Use:     "metrics <virtual-machine-id>",
	Short:   "Get virtual machine metrics",
	Long:    "Retrieve CPU, memory, disk and network usage of a Managed apps virtual machine over a trailing period.\nA value is `null` when no data was collected for that interval.\n\nUse this endpoint to check whether an app is short of CPU, memory or disk.",
	Example: "  hostinger managed-apps virtual-machines metrics 0f9c1d2e-7b4a-4c3d-9e8f-1a2b3c4d5e6f --period daily",
	ValidArgsFunction: utils.CompleteArgs(
		&utils.ArgSource{
			Value: "id",
			Fetch: func(ctx context.Context, args []string) ([]byte, int, error) {
				r, err := api.CompletionRequest().ManagedAppsListVirtualMachinesV1WithResponse(ctx)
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
			r, err := api.Request().ManagedAppsGetVirtualMachineMetricsV1WithResponse(ctx, uuid.MustParse(args[0]), params)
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
	utils.RegisterArgs(MetricsCmd, utils.UUIDArg("virtual-machine-id"))
	MetricsCmd.Flags().StringP("period", "", "", "Trailing time range: `daily` (last 24 hours, 10-minute points), `weekly` (last 7 days, 1-hour points), `monthly` (last 30 days, 1-hour points) or `6months` (last 180 days, 1-day points) (one of: daily, weekly, monthly, 6months)")
	MetricsCmd.MarkFlagRequired("period")
	MetricsCmd.RegisterFlagCompletionFunc("period", cobra.FixedCompletions([]cobra.Completion{"daily", "weekly", "monthly", "6months"}, cobra.ShellCompDirectiveNoFileComp))
}

func metricsParams(cmd *cobra.Command) *client.ManagedAppsGetVirtualMachineMetricsV1Params {
	params := &client.ManagedAppsGetVirtualMachineMetricsV1Params{}
	periodVal, _ := cmd.Flags().GetString("period")
	params.Period = client.ManagedAppsGetVirtualMachineMetricsV1ParamsPeriod(periodVal)
	return params
}
