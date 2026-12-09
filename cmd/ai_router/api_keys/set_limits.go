package api_keys

import (
	"bytes"
	"context"
	"encoding/json"

	"github.com/hostinger/api-cli/api"
	"github.com/hostinger/api-cli/output"
	"github.com/hostinger/api-cli/utils"
	"github.com/spf13/cobra"
)

var SetLimitsCmd = &cobra.Command{
	Use:               "set-limits <key-id>",
	Short:             "Set AI Router API key limits",
	Long:              "Set the limits of a specified AI Router API key: its daily and monthly spend caps in credits\n(1 credit = $0.01), blocked models, expiry date, whether it is the default key and whether unsupported\nrequest parameters are stripped.\n\nOnly the fields you send are changed. Send `null` to clear a cap, the blocked models or the expiry.\nA key's name cannot be changed.\n\nUse this endpoint to cap spending or restrict models on an existing key.",
	Example:           "  hostinger ai-router api-keys set-limits 42",
	ValidArgsFunction: cobra.NoFileCompletions,
	RunE: func(cmd *cobra.Command, args []string) error {
		args = utils.PromptedArgs(cmd, args)
		body, err := setLimitsBody(cmd)
		if err != nil {
			return err
		}
		payload, err := json.Marshal(body)
		if err != nil {
			return err
		}
		call := func(ctx context.Context) ([]byte, int, error) {
			r, err := api.Request().AiRouterSetAIRouterAPIKeyLimitsV1WithBodyWithResponse(ctx, utils.StringToInt(args[0]), "application/json", bytes.NewReader(payload))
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
	utils.RegisterArgs(SetLimitsCmd, utils.IntArg("key-id"))
	SetLimitsCmd.Flags().StringSliceP("blocked-models", "", nil, "Model codes this key cannot call, from the AI Router model catalog. Replaces the current list; `null` clears it")
	SetLimitsCmd.Flags().Float64P("budget-daily", "", 0, "Daily spend cap in credits (1 credit = $0.01), at most 10 decimal places. `0` or `null` means unlimited, otherwise at least 1")
	SetLimitsCmd.Flags().Float64P("budget-monthly", "", 0, "Monthly spend cap in credits (1 credit = $0.01), at most 10 decimal places. `0` or `null` means unlimited, otherwise at least 1. Must not be below `budget_daily`")
	SetLimitsCmd.Flags().StringP("expires-at", "", "", "When the key stops working, in the future and no later than 2038-01-19T03:14:07Z. `null` means it never expires")
	SetLimitsCmd.Flags().BoolP("is-default", "", false, "`true` makes this the account's default key and unsets the previous one; `false` on the current default key leaves the account without one")
	SetLimitsCmd.Flags().BoolP("is-strict-parameter-mode", "", false, "Strip request parameters the model does not support before it is called")
	SetLimitsCmd.RegisterFlagCompletionFunc("blocked-models", cobra.NoFileCompletions)
	SetLimitsCmd.RegisterFlagCompletionFunc("budget-daily", cobra.NoFileCompletions)
	SetLimitsCmd.RegisterFlagCompletionFunc("budget-monthly", cobra.NoFileCompletions)
	SetLimitsCmd.RegisterFlagCompletionFunc("expires-at", cobra.NoFileCompletions)
	SetLimitsCmd.RegisterFlagCompletionFunc("is-default", cobra.FixedCompletions([]cobra.Completion{"true", "false"}, cobra.ShellCompDirectiveNoFileComp))
	SetLimitsCmd.RegisterFlagCompletionFunc("is-strict-parameter-mode", cobra.FixedCompletions([]cobra.Completion{"true", "false"}, cobra.ShellCompDirectiveNoFileComp))
}

func setLimitsBody(cmd *cobra.Command) (map[string]any, error) {
	body := map[string]any{}
	if cmd.Flags().Changed("blocked-models") {
		v, _ := cmd.Flags().GetStringSlice("blocked-models")
		body["blocked_models"] = v
	}
	if cmd.Flags().Changed("budget-daily") {
		v, _ := cmd.Flags().GetFloat64("budget-daily")
		body["budget_daily"] = v
	}
	if cmd.Flags().Changed("budget-monthly") {
		v, _ := cmd.Flags().GetFloat64("budget-monthly")
		body["budget_monthly"] = v
	}
	if cmd.Flags().Changed("expires-at") {
		v, _ := cmd.Flags().GetString("expires-at")
		body["expires_at"] = v
	}
	if cmd.Flags().Changed("is-default") {
		v, _ := cmd.Flags().GetBool("is-default")
		body["is_default"] = v
	}
	if cmd.Flags().Changed("is-strict-parameter-mode") {
		v, _ := cmd.Flags().GetBool("is-strict-parameter-mode")
		body["is_strict_parameter_mode"] = v
	}
	return body, nil
}
