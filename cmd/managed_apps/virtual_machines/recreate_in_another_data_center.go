package virtual_machines

import (
	"bytes"
	"context"
	"encoding/json"

	"github.com/google/uuid"
	"github.com/hostinger/api-cli/api"
	"github.com/hostinger/api-cli/output"
	"github.com/hostinger/api-cli/utils"
	"github.com/spf13/cobra"
)

var RecreateInAnotherDataCenterCmd = &cobra.Command{
	Use:     "recreate-in-another-data-center <virtual-machine-id>",
	Short:   "Recreate virtual machine in another data center",
	Long:    "Moves the virtual machine to another data center, for when it was set up in the wrong one. It is wiped and\ncreated again there: its disk is erased, so the app's data and every file on it, the SSH keys, the root\npassword and the snapshot are lost and cannot be restored. The app is deployed again with its settings\nand compose file, without its data; when the virtual machine is stopped or not answering, its app settings\ncannot be read and the app is removed instead. The IP addresses change; the plan, hostname and temporary\ndomain stay. Backups stay in the old data center: they cannot be restored after the move and are deleted\nafter 9 days.\n\nA virtual machine can be moved once every 30 days (error 2064); a move that ends in `error` does not count.\nIts `state` must be `running`, `stopped` or `error`. Take the data center ID from List data centers; the\ndata center it already runs in, shown by Get virtual machine, and a data center without free capacity are\nrefused.\n\nReturns the move action. Follow it with its ID until it reaches `success` or `error`; the app deploy runs\nas a second action after it, listed in the virtual machine's actions.",
	Example: "  hostinger managed-apps virtual-machines recreate-in-another-data-center 0f9c1d2e-7b4a-4c3d-9e8f-1a2b3c4d5e6f --data-center-id 4",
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
		body, err := recreateInAnotherDataCenterBody(cmd)
		if err != nil {
			return err
		}
		payload, err := json.Marshal(body)
		if err != nil {
			return err
		}
		// Last step before the request: every input check has passed. Name
		// the target, which may have come from the link.
		if err := utils.Confirm(cmd, "Recreate virtual machine in another data center", args); err != nil {
			return err
		}
		call := func(ctx context.Context) ([]byte, int, error) {
			r, err := api.Request().ManagedAppsRecreateVirtualMachineInAnotherDataCenterV1WithBodyWithResponse(ctx, uuid.MustParse(args[0]), "application/json", bytes.NewReader(payload))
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
	utils.RegisterArgs(RecreateInAnotherDataCenterCmd, utils.UUIDArg("virtual-machine-id"))
	RecreateInAnotherDataCenterCmd.Flags().IntP("data-center-id", "", 0, "Data center to move the virtual machine to, from List data centers; not the one it is in")
	RecreateInAnotherDataCenterCmd.MarkFlagRequired("data-center-id")
	RecreateInAnotherDataCenterCmd.RegisterFlagCompletionFunc("data-center-id", cobra.NoFileCompletions)
	RecreateInAnotherDataCenterCmd.Flags().BoolP("yes", "y", false, "Skip the confirmation prompt")
	utils.RegisterWaitFlags(RecreateInAnotherDataCenterCmd)
}

func recreateInAnotherDataCenterBody(cmd *cobra.Command) (map[string]any, error) {
	body := map[string]any{}
	dataCenterIdVal, _ := cmd.Flags().GetInt("data-center-id")
	body["data_center_id"] = dataCenterIdVal
	return body, nil
}
