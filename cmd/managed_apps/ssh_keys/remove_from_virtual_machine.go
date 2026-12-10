package ssh_keys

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

var RemoveFromVirtualMachineCmd = &cobra.Command{
	Use:     "remove-from-virtual-machine <virtual-machine-id>",
	Short:   "Remove SSH keys from virtual machine",
	Long:    "Remove SSH public keys from the `root` user of a Managed apps virtual machine, so they can no longer log in. The\nchange is immediate and cannot be undone; add the key again to restore access. Removing a key that is not there\nchanges nothing. The virtual machine must be running.\n\nReturns every SSH key left on the virtual machine.",
	Example: "  hostinger managed-apps ssh-keys remove-from-virtual-machine 0f9c1d2e-7b4a-4c3d-9e8f-1a2b3c4d5e6f --keys 'ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAIL+tbPLwHm0eiSb18nY3aOVyGSLgxvhW3bAsnSVsNLKa'",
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
		body, err := removeFromVirtualMachineBody(cmd)
		if err != nil {
			return err
		}
		payload, err := json.Marshal(body)
		if err != nil {
			return err
		}
		// Last step before the request: every input check has passed. Name
		// the target, which may have come from the link.
		if err := utils.Confirm(cmd, "Remove SSH keys from virtual machine", args); err != nil {
			return err
		}
		call := func(ctx context.Context) ([]byte, int, error) {
			r, err := api.Request().ManagedAppsRemoveSSHKeysFromVirtualMachineV1WithBodyWithResponse(ctx, uuid.MustParse(args[0]), "application/json", bytes.NewReader(payload))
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
	utils.RegisterArgs(RemoveFromVirtualMachineCmd, utils.UUIDArg("virtual-machine-id"))
	RemoveFromVirtualMachineCmd.Flags().StringSliceP("keys", "", nil, "The `key` of each SSH key to remove, as the SSH key list returns it. Every line of that key on the virtual machine is removed, whatever its comment")
	RemoveFromVirtualMachineCmd.MarkFlagRequired("keys")
	RemoveFromVirtualMachineCmd.RegisterFlagCompletionFunc("keys", cobra.NoFileCompletions)
	RemoveFromVirtualMachineCmd.Flags().BoolP("yes", "y", false, "Skip the confirmation prompt")
}

func removeFromVirtualMachineBody(cmd *cobra.Command) (map[string]any, error) {
	body := map[string]any{}
	keysVal, _ := cmd.Flags().GetStringSlice("keys")
	body["keys"] = keysVal
	return body, nil
}
