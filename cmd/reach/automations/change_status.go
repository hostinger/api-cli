package automations

import (
	"bytes"
	"context"
	"encoding/json"

	"github.com/hostinger/api-cli/api"
	"github.com/hostinger/api-cli/output"
	"github.com/hostinger/api-cli/utils"
	"github.com/spf13/cobra"
)

var ChangeStatusCmd = &cobra.Command{
	Use:     "change-status <profile-uuid> <automation-uuid>",
	Short:   "Change automation status",
	Long:    "Turn an automation on, pause it, or move it back to draft.\n\nSetting `active` starts sending real email to every contact who hits the trigger from then on, counted\nagainst the plan's email limits, and email already sent cannot be taken back. Confirm with the user\nbefore turning an automation on. Contacts who matched before activation are not added. Activation needs\na connected sending domain, a trigger step and a sender email and template on every `send_email` step,\notherwise it is refused with 422 naming what is missing. Pausing is undone by setting `active` again.\nSteps can only be added, edited or deleted while the automation is not `active`: pause it, change the\nsteps, then set `active` again.\nPlans without automation activation get 402 for every status, pausing included. Get the automation\nafterwards to read its new status.",
	Example: "  hostinger reach automations change-status 550e8400-e09b-41d4-a716-400055000000 550e8400-e09b-41d4-a716-400055000000 --status active",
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
	),
	RunE: func(cmd *cobra.Command, args []string) error {
		args = utils.PromptedArgs(cmd, args)
		if err := utils.EnumCheck(cmd, "status", []string{"active", "paused", "draft"}); err != nil {
			return err
		}
		body, err := changeStatusBody(cmd)
		if err != nil {
			return err
		}
		payload, err := json.Marshal(body)
		if err != nil {
			return err
		}
		call := func(ctx context.Context) ([]byte, int, error) {
			r, err := api.Request().ReachChangeAutomationStatusV1WithBodyWithResponse(ctx, args[0], args[1], "application/json", bytes.NewReader(payload))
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
	utils.RegisterArgs(ChangeStatusCmd, utils.StringArg("profile-uuid"), utils.StringArg("automation-uuid"))
	ChangeStatusCmd.Flags().StringP("status", "", "", "`active` starts sending email to contacts who meet the trigger. `paused` stops it; contacts already in the workflow wait until it is resumed. `draft` takes it back to editing. (one of: active, paused, draft)")
	ChangeStatusCmd.MarkFlagRequired("status")
	ChangeStatusCmd.RegisterFlagCompletionFunc("status", cobra.FixedCompletions([]cobra.Completion{"active", "paused", "draft"}, cobra.ShellCompDirectiveNoFileComp))
}

func changeStatusBody(cmd *cobra.Command) (map[string]any, error) {
	body := map[string]any{}
	statusVal, _ := cmd.Flags().GetString("status")
	body["status"] = statusVal
	return body, nil
}
