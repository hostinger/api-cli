package automations

import (
	"context"

	"github.com/hostinger/api-cli/api"
	"github.com/hostinger/api-cli/output"
	"github.com/hostinger/api-cli/utils"
	"github.com/spf13/cobra"
)

var DeleteStepCmd = &cobra.Command{
	Use:     "delete-step <profile-uuid> <automation-uuid> <step-uuid>",
	Short:   "Delete automation step",
	Long:    "Permanently delete one step from the workflow of an automation. This cannot be undone, so confirm with\nthe user first.\n\nDeleting a `decision` step also deletes every step in both of its branches, and the step that followed\nthe deleted one is attached to its parent. Steps can only be deleted while the automation is not\n`active`, otherwise the request is refused with 409: pause it first with the change automation status\noperation, make the changes, then set it back to `active`. The trigger step cannot be deleted (422):\nchange it with the update automation step operation instead.",
	Example: "  hostinger reach automations delete-step 550e8400-e09b-41d4-a716-400055000000 550e8400-e09b-41d4-a716-400055000000 2080cc86-e026-4f7b-9598-d4132f8c7c2f",
	ValidArgsFunction: utils.CompleteArgs(
		nil,
		&utils.ArgSource{
			Value: "uuid",
			Fetch: func(ctx context.Context, args []string) ([]byte, int, error) {
				r, err := api.CompletionRequest().ReachListAutomationsV1WithResponse(ctx, args[0], nil)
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
		if err := utils.Confirm(cmd, "Delete automation step", args); err != nil {
			return err
		}
		call := func(ctx context.Context) ([]byte, int, error) {
			r, err := api.Request().ReachDeleteAutomationStepV1WithResponse(ctx, args[0], args[1], args[2])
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
	utils.RegisterArgs(DeleteStepCmd, utils.StringArg("profile-uuid"), utils.StringArg("automation-uuid"), utils.StringArg("step-uuid"))
	DeleteStepCmd.Flags().BoolP("yes", "y", false, "Skip the confirmation prompt")
}
