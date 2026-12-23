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

var CreateCmd = &cobra.Command{
	Use:               "create <profile-uuid>",
	Short:             "Create automation",
	Long:              "Create an automation in a profile. It is saved as a `draft`, so it sends nothing.\n\nEvery `type` other than `custom` comes with its whole workflow built from a template (for example\n`welcome` is a new-contact trigger followed by one email): list its steps, set each email step's\nsender, template and subject with the update automation step operation, then turn it on with the\nchange automation status operation. A `custom` automation starts with no steps: add them with the add\nautomation step operation, the trigger first. `ecommerce_*` types return 404 when the profile has no\nconnected store.",
	Example:           "  hostinger reach automations create 550e8400-e09b-41d4-a716-400055000000 --name 'Welcome new subscribers' --type welcome",
	ValidArgsFunction: cobra.NoFileCompletions,
	RunE: func(cmd *cobra.Command, args []string) error {
		args = utils.PromptedArgs(cmd, args)
		if err := utils.EnumCheck(cmd, "type", []string{"welcome", "welcome_series", "promotional_series", "trust_building_series", "ecommerce_abandoned_cart", "ecommerce_recommend_after_purchase", "ecommerce_post_purchase", "ecommerce_discount_after_purchase", "ecommerce_second_purchase_nudge", "ecommerce_vip_reward", "ecommerce_win_back_lapsed", "re_engagement_non_openers", "re_engagement_non_clickers", "inactivity_win_back", "anniversary_reward", "feedback_request", "form_submitted", "custom"}); err != nil {
			return err
		}
		body, err := createBody(cmd)
		if err != nil {
			return err
		}
		payload, err := json.Marshal(body)
		if err != nil {
			return err
		}
		call := func(ctx context.Context) ([]byte, int, error) {
			r, err := api.Request().ReachCreateAutomationV1WithBodyWithResponse(ctx, args[0], "application/json", bytes.NewReader(payload))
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
	utils.RegisterArgs(CreateCmd, utils.StringArg("profile-uuid"))
	CreateCmd.Flags().StringP("name", "", "", "")
	CreateCmd.Flags().StringP("segment-uuid", "", "", "Purchase segment the automation starts from. Only accepted for `ecommerce_second_purchase_nudge`, `ecommerce_vip_reward` and `ecommerce_win_back_lapsed`.")
	CreateCmd.Flags().StringP("type", "", "", "What kind of workflow this is. Use `custom` to build one from scratch. (one of: welcome, welcome_series, promotional_series, trust_building_series, ecommerce_abandoned_cart, ecommerce_recommend_after_purchase, ecommerce_post_purchase, ecommerce_discount_after_purchase, ecommerce_second_purchase_nudge, ecommerce_vip_reward, ecommerce_win_back_lapsed, re_engagement_non_openers, re_engagement_non_clickers, inactivity_win_back, anniversary_reward, feedback_request, form_submitted, custom)")
	CreateCmd.MarkFlagRequired("name")
	CreateCmd.MarkFlagRequired("type")
	CreateCmd.RegisterFlagCompletionFunc("name", cobra.NoFileCompletions)
	CreateCmd.RegisterFlagCompletionFunc("segment-uuid", cobra.NoFileCompletions)
	CreateCmd.RegisterFlagCompletionFunc("type", cobra.FixedCompletions([]cobra.Completion{"welcome", "welcome_series", "promotional_series", "trust_building_series", "ecommerce_abandoned_cart", "ecommerce_recommend_after_purchase", "ecommerce_post_purchase", "ecommerce_discount_after_purchase", "ecommerce_second_purchase_nudge", "ecommerce_vip_reward", "ecommerce_win_back_lapsed", "re_engagement_non_openers", "re_engagement_non_clickers", "inactivity_win_back", "anniversary_reward", "feedback_request", "form_submitted", "custom"}, cobra.ShellCompDirectiveNoFileComp))
}

func createBody(cmd *cobra.Command) (map[string]any, error) {
	body := map[string]any{}
	nameVal, _ := cmd.Flags().GetString("name")
	body["name"] = nameVal
	if cmd.Flags().Changed("segment-uuid") {
		v, _ := cmd.Flags().GetString("segment-uuid")
		body["segment_uuid"] = v
	}
	typeVal, _ := cmd.Flags().GetString("type")
	body["type"] = typeVal
	return body, nil
}
