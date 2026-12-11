package firewalls

import (
	"context"

	"github.com/google/uuid"
	"github.com/hostinger/api-cli/api"
	"github.com/hostinger/api-cli/output"
	"github.com/hostinger/api-cli/utils"
	"github.com/spf13/cobra"
)

var DeactivateOnVirtualMachineCmd = &cobra.Command{
	Use:     "deactivate-on-virtual-machine <virtual-machine-id> <firewall-id>",
	Short:   "Deactivate firewall on virtual machine",
	Long:    "Deactivate a firewall of a Managed apps virtual machine, keeping its rules. With every firewall deactivated, all\ninbound traffic is allowed. The virtual machine must be running or stopped.\n\nReturns the action that applies the change. Follow it with its ID until it reaches `success` or `error`.",
	Example: "  hostinger managed-apps firewalls deactivate-on-virtual-machine 0f9c1d2e-7b4a-4c3d-9e8f-1a2b3c4d5e6f 3",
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
		&utils.ArgSource{
			Value: "id",
			Fetch: func(ctx context.Context, args []string) ([]byte, int, error) {
				a0, err := utils.ParseUUIDArg(args[0])
				if err != nil {
					return nil, 0, err
				}
				r, err := api.CompletionRequest().ManagedAppsListFirewallsV1WithResponse(ctx, a0)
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
		if err := utils.Confirm(cmd, "Deactivate firewall on virtual machine", args); err != nil {
			return err
		}
		call := func(ctx context.Context) ([]byte, int, error) {
			r, err := api.Request().ManagedAppsDeactivateFirewallOnVirtualMachineV1WithResponse(ctx, uuid.MustParse(args[0]), utils.StringToInt(args[1]))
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
	utils.RegisterArgs(DeactivateOnVirtualMachineCmd, utils.UUIDArg("virtual-machine-id"), utils.IntArg("firewall-id"))
	DeactivateOnVirtualMachineCmd.Flags().BoolP("yes", "y", false, "Skip the confirmation prompt")
	utils.RegisterWaitFlags(DeactivateOnVirtualMachineCmd)
}
