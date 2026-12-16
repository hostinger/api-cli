package backups

import (
	"context"

	"github.com/google/uuid"
	"github.com/hostinger/api-cli/api"
	"github.com/hostinger/api-cli/client"
	"github.com/hostinger/api-cli/output"
	"github.com/hostinger/api-cli/utils"
	"github.com/spf13/cobra"
)

var ListVirtualMachineCmd = &cobra.Command{
	Use:     "list-virtual-machine <virtual-machine-id>",
	Short:   "List virtual machine backups",
	Long:    "Retrieve the backups of a Managed apps virtual machine, newest first: queued, running and completed ones,\nand failed or cancelled ones for two days.\n\nUse the ID of a `completed` backup to restore it.",
	Example: "  hostinger managed-apps backups list-virtual-machine 0f9c1d2e-7b4a-4c3d-9e8f-1a2b3c4d5e6f",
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
		if err := utils.EnumCheck(cmd, "type", []string{"daily", "weekly"}); err != nil {
			return err
		}
		params := listVirtualMachineParams(cmd)
		call := func(ctx context.Context) ([]byte, int, error) {
			r, err := api.Request().ManagedAppsListVirtualMachineBackupsV1WithResponse(ctx, uuid.MustParse(args[0]), params)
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
	utils.RegisterArgs(ListVirtualMachineCmd, utils.UUIDArg("virtual-machine-id"))
	ListVirtualMachineCmd.Flags().StringP("type", "", "", "Only backups of this type (one of: daily, weekly)")
	ListVirtualMachineCmd.RegisterFlagCompletionFunc("type", cobra.FixedCompletions([]cobra.Completion{"daily", "weekly"}, cobra.ShellCompDirectiveNoFileComp))
}

func listVirtualMachineParams(cmd *cobra.Command) *client.ManagedAppsListVirtualMachineBackupsV1Params {
	params := &client.ManagedAppsListVirtualMachineBackupsV1Params{}
	if cmd.Flags().Changed("type") {
		v, _ := cmd.Flags().GetString("type")
		e := client.ManagedAppsListVirtualMachineBackupsV1ParamsType(v)
		params.Type = &e
	}
	return params
}
