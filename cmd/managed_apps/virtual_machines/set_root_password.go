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

var SetRootPasswordCmd = &cobra.Command{
	Use:     "set-root-password <virtual-machine-id>",
	Short:   "Set virtual machine root password",
	Long:    "Set the password of the `root` user on a Managed apps virtual machine. The virtual machine must be running.\nA password that does not meet the rules, or that appears in known data leaks, is refused before anything\nchanges.\n\nReturns the action that sets the password. Follow it with its ID until it reaches `success` or `error`.",
	Example: "  hostinger managed-apps virtual-machines set-root-password 0f9c1d2e-7b4a-4c3d-9e8f-1a2b3c4d5e6f --password 'oMeNRustosIO7#'",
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
		body, err := setRootPasswordBody(cmd)
		if err != nil {
			return err
		}
		payload, err := json.Marshal(body)
		if err != nil {
			return err
		}
		call := func(ctx context.Context) ([]byte, int, error) {
			r, err := api.Request().ManagedAppsSetVirtualMachineRootPasswordV1WithBodyWithResponse(ctx, uuid.MustParse(args[0]), "application/json", bytes.NewReader(payload))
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
	utils.RegisterArgs(SetRootPasswordCmd, utils.UUIDArg("virtual-machine-id"))
	SetRootPasswordCmd.Flags().StringP("password", "", "", "Root password for the virtual machine. 12 to 50 latin letters, numbers and symbols, with an uppercase letter, a lowercase letter, a number and at least one of -().&@?'#;/,+ (no other symbols). Known compromised passwords are rejected.")
	SetRootPasswordCmd.MarkFlagRequired("password")
	SetRootPasswordCmd.RegisterFlagCompletionFunc("password", cobra.NoFileCompletions)
	utils.RegisterWaitFlags(SetRootPasswordCmd)
}

func setRootPasswordBody(cmd *cobra.Command) (map[string]any, error) {
	body := map[string]any{}
	passwordVal, _ := cmd.Flags().GetString("password")
	body["password"] = passwordVal
	return body, nil
}
