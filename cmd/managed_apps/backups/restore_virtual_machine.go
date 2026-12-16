package backups

import (
	"context"

	"github.com/google/uuid"
	"github.com/hostinger/api-cli/api"
	"github.com/hostinger/api-cli/output"
	"github.com/hostinger/api-cli/utils"
	"github.com/spf13/cobra"
)

var RestoreVirtualMachineCmd = &cobra.Command{
	Use:     "restore-virtual-machine <virtual-machine-id> <backup-id>",
	Short:   "Restore virtual machine backup",
	Long:    "Restore the disk of a Managed apps virtual machine to a backup. The disk goes back to the day the backup was\ntaken: every change made on the virtual machine since then is lost and cannot be recovered. The snapshot\nof the virtual machine is deleted too, and the virtual machine restarts.\n\nOnly `completed` backups can be restored; any other answers 404. The virtual machine must be running,\nstopped or in error, with no unfinished actions.\n\nReturns the restore action. Follow it with its ID until it reaches `success` or `error`.",
	Example: "  hostinger managed-apps backups restore-virtual-machine 0f9c1d2e-7b4a-4c3d-9e8f-1a2b3c4d5e6f 7",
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
		nil,
	),
	RunE: func(cmd *cobra.Command, args []string) error {
		args = utils.PromptedArgs(cmd, args)
		// Last step before the request: every input check has passed. Name
		// the target, which may have come from the link.
		if err := utils.Confirm(cmd, "Restore virtual machine backup", args); err != nil {
			return err
		}
		call := func(ctx context.Context) ([]byte, int, error) {
			r, err := api.Request().ManagedAppsRestoreVirtualMachineBackupV1WithResponse(ctx, uuid.MustParse(args[0]), utils.StringToInt(args[1]))
			if err != nil {
				return nil, 0, err
			}
			return r.Body, r.StatusCode(), nil
		}
		respBody, status, err := call(cmd.Context())
		if err != nil {
			return err
		}
		var waitErr error
		if wait, _ := cmd.Flags().GetBool("wait"); wait && status < 300 {
			respBody, status, waitErr = utils.Wait(cmd, respBody, utils.WaitSpec{
				IDField:    "id",
				StateField: "state",
				Done:       []string{"success"},
				Failed:     []string{"error"},
			}, func(ctx context.Context, id string) ([]byte, int, error) {
				r, err := api.Request().ManagedAppsGetActionV1WithResponse(ctx, uuid.MustParse(args[0]), utils.StringToInt(id))
				if err != nil {
					return nil, 0, err
				}
				return r.Body, r.StatusCode(), nil
			})
			if respBody == nil {
				return waitErr
			}
		}
		if err := output.Format(cmd, respBody, status); err != nil {
			return err
		}
		return waitErr
	},
}

func init() {
	utils.RegisterArgs(RestoreVirtualMachineCmd, utils.UUIDArg("virtual-machine-id"), utils.IntArg("backup-id"))
	RestoreVirtualMachineCmd.Flags().BoolP("yes", "y", false, "Skip the confirmation prompt")
	utils.RegisterWaitFlags(RestoreVirtualMachineCmd)
}
