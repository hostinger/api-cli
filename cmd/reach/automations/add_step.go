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

var AddStepCmd = &cobra.Command{
	Use:     "add-step <profile-uuid> <automation-uuid>",
	Short:   "Add automation step",
	Long:    "Add a step to the workflow of an automation and get the new step back.\n\nStart an empty workflow with its `trigger` step, sent without `parent_uuid`; an automation has one\ntrigger, so a second one is refused with 422 (change it with the update automation step operation).\nAttach each following step to the step it follows with `parent_uuid`, the `uuid` returned for that\nstep; after a `decision` step also send `branch`, otherwise 422. Steps can only be added while the\nautomation is not `active`, otherwise the request is refused with 409: pause it first with the change\nautomation status operation, make the changes, then set it back to `active`. A `type` and\n`value` that do not belong together are refused with 422.\n\nJSON flags take inline JSON, @file.json, or - to read stdin. Example values:\n\n  --step-config\n    {}",
	Example: "  hostinger reach automations add-step 550e8400-e09b-41d4-a716-400055000000 550e8400-e09b-41d4-a716-400055000000 --type action --value delay",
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
		if err := utils.EnumCheck(cmd, "branch", []string{"yes", "no"}); err != nil {
			return err
		}
		if err := utils.EnumCheck(cmd, "type", []string{"trigger", "action", "conditional"}); err != nil {
			return err
		}
		if err := utils.EnumCheck(cmd, "value", []string{"new_contact", "new_segment_contact", "contact_entered_segment", "form_submitted", "webhook", "send_welcome_email", "send_email", "send_campaign", "decision", "delay"}); err != nil {
			return err
		}
		body, err := addStepBody(cmd)
		if err != nil {
			return err
		}
		payload, err := json.Marshal(body)
		if err != nil {
			return err
		}
		call := func(ctx context.Context) ([]byte, int, error) {
			r, err := api.Request().ReachAddAutomationStepV1WithBodyWithResponse(ctx, args[0], args[1], "application/json", bytes.NewReader(payload))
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
	utils.RegisterArgs(AddStepCmd, utils.StringArg("profile-uuid"), utils.StringArg("automation-uuid"))
	AddStepCmd.Flags().StringP("branch", "", "", "Required when `parent_uuid` is a `decision` step: `yes` for contacts that meet its conditions, `no` for the rest. (one of: yes, no)")
	AddStepCmd.Flags().StringP("parent-uuid", "", "", "The step this one follows. Required for every step except the trigger; a trigger is the first step and takes no parent. For a step after a `decision` step, send the decision step's UUID together with `branch`.")
	AddStepCmd.Flags().StringP("step-config", "", "", "Step configuration, returned as `config` when you list the steps; the shape depends on `value`: - `send_email`: `params` with `sender_email`, `sender_name`, `subject`, `template_uuid` and optionally `preheader`. The step's own email is created for you, so never send `campaign_uuid`. - `delay`: `{\"unit\": \"days\", \"value\": 2}`; `unit` is `minutes`, `hours`, `days`, `weeks` or `timestamp`, which takes an ISO date as `value`. - `decision`: `condition_type` (`email_engagement` or `segment_membership`), `logic` (`and`: all conditions must hold, `or`: at least one) and `conditions`, each with the same `type` as `condition_type`; a `segment_membership` condition is `{\"type\": \"segment_membership\", \"match\": \"equals\", \"segment_uuid\": \"...\"}`, up to 10 distinct segments. - `new_segment_contact` and `contact_entered_segment`: `{\"segment_uuids\": [\"...\"]}`. - `form_submitted`: `form_uuid` and optionally `new_contacts_only`. - `webhook`: `{\"webhooks\": [\"cart.abandoned\"]}`. - `new_contact` needs none. List the steps of an existing automation to see complete configurations. (JSON, @file or -; shape in the help above)")
	AddStepCmd.Flags().StringP("type", "", "", "Role of the step. A workflow has one `trigger` as its entry point, followed by `action` steps that send email or wait and `conditional` steps that branch. `type` and `value` must belong together: `trigger` takes `new_contact`, `new_segment_contact`, `contact_entered_segment`, `form_submitted`, `webhook` or `send_campaign`, `action` takes `send_welcome_email`, `send_email` or `delay`, and `conditional` takes `decision`. (one of: trigger, action, conditional)")
	AddStepCmd.Flags().StringP("value", "", "", "The concrete trigger, action, decision or delay this step performs. (one of: new_contact, new_segment_contact, contact_entered_segment, form_submitted, webhook, send_welcome_email, send_email, send_campaign, decision, delay)")
	AddStepCmd.MarkFlagRequired("type")
	AddStepCmd.MarkFlagRequired("value")
	AddStepCmd.RegisterFlagCompletionFunc("branch", cobra.FixedCompletions([]cobra.Completion{"yes", "no"}, cobra.ShellCompDirectiveNoFileComp))
	AddStepCmd.RegisterFlagCompletionFunc("parent-uuid", cobra.NoFileCompletions)
	AddStepCmd.RegisterFlagCompletionFunc("step-config", cobra.FixedCompletions(nil, cobra.ShellCompDirectiveDefault))
	AddStepCmd.RegisterFlagCompletionFunc("type", cobra.FixedCompletions([]cobra.Completion{"trigger", "action", "conditional"}, cobra.ShellCompDirectiveNoFileComp))
	AddStepCmd.RegisterFlagCompletionFunc("value", cobra.FixedCompletions([]cobra.Completion{"new_contact", "new_segment_contact", "contact_entered_segment", "form_submitted", "webhook", "send_welcome_email", "send_email", "send_campaign", "decision", "delay"}, cobra.ShellCompDirectiveNoFileComp))
}

func addStepBody(cmd *cobra.Command) (map[string]any, error) {
	body := map[string]any{}
	if cmd.Flags().Changed("branch") {
		v, _ := cmd.Flags().GetString("branch")
		body["branch"] = v
	}
	if cmd.Flags().Changed("parent-uuid") {
		v, _ := cmd.Flags().GetString("parent-uuid")
		body["parent_uuid"] = v
	}
	if cmd.Flags().Changed("step-config") {
		stepConfigVal, _ := cmd.Flags().GetString("step-config")
		stepConfigValJSON, err := utils.JSONValue(stepConfigVal, "step-config")
		if err != nil {
			return nil, err
		}
		body["step_config"] = stepConfigValJSON
	}
	typeVal, _ := cmd.Flags().GetString("type")
	body["type"] = typeVal
	valueVal, _ := cmd.Flags().GetString("value")
	body["value"] = valueVal
	return body, nil
}
