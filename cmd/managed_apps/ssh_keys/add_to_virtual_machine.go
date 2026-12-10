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

var AddToVirtualMachineCmd = &cobra.Command{
	Use:     "add-to-virtual-machine <virtual-machine-id>",
	Short:   "Add SSH keys to virtual machine",
	Long:    "Add SSH public keys to the `root` user of a Managed apps virtual machine, so their owners can log in with\n`ssh root@<IP address>`. Adding a key grants root access, right away. Adding a key that is already there\nreplaces its comment. If any key is invalid, nothing is added. RSA and DSA keys are refused. The virtual\nmachine must be running.\n\nReturns every SSH key on the virtual machine after the change.",
	Example: "  hostinger managed-apps ssh-keys add-to-virtual-machine 0f9c1d2e-7b4a-4c3d-9e8f-1a2b3c4d5e6f --keys 'ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAIL+tbPLwHm0eiSb18nY3aOVyGSLgxvhW3bAsnSVsNLKa me@laptop'",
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
		body, err := addToVirtualMachineBody(cmd)
		if err != nil {
			return err
		}
		payload, err := json.Marshal(body)
		if err != nil {
			return err
		}
		call := func(ctx context.Context) ([]byte, int, error) {
			r, err := api.Request().ManagedAppsAddSSHKeysToVirtualMachineV1WithBodyWithResponse(ctx, uuid.MustParse(args[0]), "application/json", bytes.NewReader(payload))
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
	utils.RegisterArgs(AddToVirtualMachineCmd, utils.UUIDArg("virtual-machine-id"))
	AddToVirtualMachineCmd.Flags().StringSliceP("keys", "", nil, "SSH public key lines to add, each as in id_ed25519.pub: the type (ssh-ed25519, ecdsa-sha2-nistp256, ecdsa-sha2-nistp384 or ecdsa-sha2-nistp521), the base64 key and an optional comment. Never a private key")
	AddToVirtualMachineCmd.MarkFlagRequired("keys")
	AddToVirtualMachineCmd.RegisterFlagCompletionFunc("keys", cobra.NoFileCompletions)
}

func addToVirtualMachineBody(cmd *cobra.Command) (map[string]any, error) {
	body := map[string]any{}
	keysVal, _ := cmd.Flags().GetStringSlice("keys")
	body["keys"] = keysVal
	return body, nil
}
