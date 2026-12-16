package virtual_machines

import (
	"context"

	"github.com/hostinger/api-cli/api"
	"github.com/hostinger/api-cli/output"
	"github.com/hostinger/api-cli/utils"
	"github.com/spf13/cobra"
)

var RemoveCpuLimitCmd = &cobra.Command{
	Use:     "remove-cpu-limit <virtual-machine-id>",
	Short:   "Remove CPU limit",
	Long:    "Remove the CPU limit (throttling) applied to a specified virtual machine after sustained high CPU usage.\n\nOnly one manual removal is allowed per 7 days per virtual machine. Once that quota is used, the\nlimit is lifted automatically after CPU usage stays well below the limit; no exact time can be given.\n\nUse this endpoint to restore full CPU performance after fixing what caused the high CPU usage.\n\n400 `[VPS:2057]`: no CPU limit is applied to the virtual machine.\n400 `[VPS:2006]`: the manual removal was already used in the last 7 days.",
	Example: "  hostinger vps virtual-machines remove-cpu-limit 1268054",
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
		// Last step before the request: every input check has passed. Name
		// the target, which may have come from the link.
		if err := utils.Confirm(cmd, "Remove CPU limit", args); err != nil {
			return err
		}
		call := func(ctx context.Context) ([]byte, int, error) {
			r, err := api.Request().VPSRemoveCPULimitV1WithResponse(ctx, utils.StringToInt(args[0]))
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
	utils.RegisterArgs(RemoveCpuLimitCmd, utils.IntArg("virtual-machine-id"))
	RemoveCpuLimitCmd.Flags().BoolP("yes", "y", false, "Skip the confirmation prompt")
}
