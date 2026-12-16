package actions

import (
	"context"

	"github.com/hostinger/api-cli/api"
	"github.com/hostinger/api-cli/output"
	"github.com/hostinger/api-cli/utils"
	"github.com/spf13/cobra"
)

var OngoingCmd = &cobra.Command{
	Use:     "ongoing <virtual-machine-id>",
	Short:   "Get ongoing action",
	Long:    "Retrieve the action currently running on a specified virtual machine and whether new actions are locked.\n\n`data` is `null` when no action is running. `actions_lock` is `locked` while the virtual machine\ncannot accept a new action.\n\nUse this endpoint before starting a new action, or while waiting for one to finish\n(backups, restores, recreate, etc.).",
	Example: "  hostinger vps actions ongoing 1268054",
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
			r, err := api.Request().VPSGetOngoingActionV1WithResponse(ctx, utils.StringToInt(args[0]))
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
	utils.RegisterArgs(OngoingCmd, utils.IntArg("virtual-machine-id"))
}
