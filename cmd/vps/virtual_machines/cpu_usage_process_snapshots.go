package virtual_machines

import (
	"context"

	"github.com/hostinger/api-cli/api"
	"github.com/hostinger/api-cli/output"
	"github.com/hostinger/api-cli/utils"
	"github.com/spf13/cobra"
)

var CpuUsageProcessSnapshotsCmd = &cobra.Command{
	Use:     "cpu-usage-process-snapshots <virtual-machine-id>",
	Short:   "Get CPU usage process snapshots",
	Long:    "Retrieve the processes recorded when a specified virtual machine reached high CPU usage.\n\nReturns up to 3 latest snapshots from the last 30 days, newest first. A snapshot is recorded\nwhen the virtual machine hits high CPU usage (CPU limit applied, or the virtual machine stopped\nor suspended for CPU overuse). Processes of one snapshot share the same `created_at` and are\nordered by CPU usage, highest first.\n\nThis is not live `ps` output, and long command lines are truncated. An empty list means no\nsnapshot was recorded in the last 30 days.\n\nUse this endpoint to find which processes caused a CPU limit.\n\n400 `[VPS:2012]`: process snapshots are temporarily unavailable, retry later.",
	Example: "  hostinger vps virtual-machines cpu-usage-process-snapshots 1268054",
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
		call := func(ctx context.Context) ([]byte, int, error) {
			r, err := api.Request().VPSGetCPUUsageProcessSnapshotsV1WithResponse(ctx, utils.StringToInt(args[0]))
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
	utils.RegisterArgs(CpuUsageProcessSnapshotsCmd, utils.IntArg("virtual-machine-id"))
}
