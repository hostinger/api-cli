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

var UpdateStepCmd = &cobra.Command{
	Use:     "update-step <profile-uuid> <automation-uuid> <step-uuid>",
	Short:   "Update automation step",
	Long:    "Change the value or configuration of one step and get the updated step back.\n\n`step_config` is merged into the current configuration, so send only the keys to change. A `decision`\nstep keeps `yes_uuid` and `no_uuid` unless sent; a new `condition_type`, or a `preset`, replaces its\nconditions, `campaign_uuid` and `step_uuid` replace each other, and `email_engagement` resets `logic`\nto `and` unless sent. Changing `value` must keep\nthe step type (a trigger stays a trigger, otherwise 422) and replaces the whole configuration; a step\ncannot become a `send_email` step this way (422), so delete it and add a new one. For a `send_email`\nstep you usually set `step_config.params.sender_email`, `template_uuid`, `subject` and `sender_name`;\nthe step always edits its own email, so a `campaign_uuid` is ignored. Steps can only be edited while\nthe automation is not `active`, otherwise the request is refused with 409: pause it first with the\nchange automation status operation, make the changes, then set it back to `active`. The step stays\nwhere it is in the workflow: to move it, delete it and add it again.\n\nJSON flags take inline JSON, @file.json, or - to read stdin. Example values:\n\n  --step-config\n    {}",
	Example: "  hostinger reach automations update-step 550e8400-e09b-41d4-a716-400055000000 550e8400-e09b-41d4-a716-400055000000 2080cc86-e026-4f7b-9598-d4132f8c7c2f",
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
		if err := utils.EnumCheck(cmd, "value", []string{"new_contact", "new_segment_contact", "contact_entered_segment", "form_submitted", "webhook", "send_welcome_email", "send_email", "send_campaign", "decision", "delay"}); err != nil {
			return err
		}
		body, err := updateStepBody(cmd)
		if err != nil {
			return err
		}
		payload, err := json.Marshal(body)
		if err != nil {
			return err
		}
		call := func(ctx context.Context) ([]byte, int, error) {
			r, err := api.Request().ReachUpdateAutomationStepV1WithBodyWithResponse(ctx, args[0], args[1], args[2], "application/json", bytes.NewReader(payload))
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
	utils.RegisterArgs(UpdateStepCmd, utils.StringArg("profile-uuid"), utils.StringArg("automation-uuid"), utils.StringArg("step-uuid"))
	UpdateStepCmd.Flags().StringP("step-config", "", "", "Configuration keys to change, returned as `config` when you list the steps. It is merged into the current configuration (see the operation for the `decision` keys that replace each other), unless `value` changes too, which replaces the whole configuration. The shape depends on the step value: see the add automation step operation for examples, and list the automation steps to see the current configuration. (JSON, @file or -; shape in the help above)")
	UpdateStepCmd.Flags().StringP("value", "", "", "The concrete trigger, action, decision or delay this step performs. It must keep the step type: a trigger stays a trigger. (one of: new_contact, new_segment_contact, contact_entered_segment, form_submitted, webhook, send_welcome_email, send_email, send_campaign, decision, delay)")
	UpdateStepCmd.RegisterFlagCompletionFunc("step-config", cobra.FixedCompletions(nil, cobra.ShellCompDirectiveDefault))
	UpdateStepCmd.RegisterFlagCompletionFunc("value", cobra.FixedCompletions([]cobra.Completion{"new_contact", "new_segment_contact", "contact_entered_segment", "form_submitted", "webhook", "send_welcome_email", "send_email", "send_campaign", "decision", "delay"}, cobra.ShellCompDirectiveNoFileComp))
}

func updateStepBody(cmd *cobra.Command) (map[string]any, error) {
	body := map[string]any{}
	if cmd.Flags().Changed("step-config") {
		stepConfigVal, _ := cmd.Flags().GetString("step-config")
		stepConfigValJSON, err := utils.JSONValue(stepConfigVal, "step-config")
		if err != nil {
			return nil, err
		}
		body["step_config"] = stepConfigValJSON
	}
	if cmd.Flags().Changed("value") {
		v, _ := cmd.Flags().GetString("value")
		body["value"] = v
	}
	return body, nil
}
