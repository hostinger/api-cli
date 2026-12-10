package firewalls

import (
	"context"

	"github.com/google/uuid"
	"github.com/hostinger/api-cli/api"
	"github.com/hostinger/api-cli/output"
	"github.com/hostinger/api-cli/utils"
	"github.com/spf13/cobra"
)

var RemoveRuleCmd = &cobra.Command{
	Use:     "remove-rule <virtual-machine-id> <firewall-id> <rule-id>",
	Short:   "Remove firewall rule",
	Long:    "Delete a rule of a firewall of a Managed apps virtual machine. The rule cannot be restored. On an enabled\nfirewall the change is not applied until you sync the firewalls.\n\nReturns the firewall with its rules.",
	Example: "  hostinger managed-apps firewalls remove-rule 0f9c1d2e-7b4a-4c3d-9e8f-1a2b3c4d5e6f 3 12",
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
		nil,
	),
	RunE: func(cmd *cobra.Command, args []string) error {
		args = utils.PromptedArgs(cmd, args)
		// Last step before the request: every input check has passed. Name
		// the target, which may have come from the link.
		if err := utils.Confirm(cmd, "Remove firewall rule", args); err != nil {
			return err
		}
		call := func(ctx context.Context) ([]byte, int, error) {
			r, err := api.Request().ManagedAppsRemoveFirewallRuleV1WithResponse(ctx, uuid.MustParse(args[0]), utils.StringToInt(args[1]), utils.StringToInt(args[2]))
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
	utils.RegisterArgs(RemoveRuleCmd, utils.UUIDArg("virtual-machine-id"), utils.IntArg("firewall-id"), utils.IntArg("rule-id"))
	RemoveRuleCmd.Flags().BoolP("yes", "y", false, "Skip the confirmation prompt")
}
