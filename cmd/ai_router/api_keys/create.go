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

var CreateCmd = &cobra.Command{
	Use:               "create",
	Short:             "Create AI Router API key",
	Long:              "Create a new AI Router API key, optionally with daily and monthly spend caps in credits\n(1 credit = $0.01), blocked models and an expiry date.\n\nThe response contains the plaintext key in `api_key`. Store it securely: pass it as a Bearer token in\nthe `Authorization` header of your AI Router requests. The first key of an account becomes its\ndefault key. An account can have up to 256 keys.\n\nUse this endpoint to give an application or teammate its own key to the AI Router.",
	Example:           "  hostinger ai-router api-keys create --name Production",
	ValidArgsFunction: cobra.NoFileCompletions,
	RunE: func(cmd *cobra.Command, args []string) error {
		args = utils.PromptedArgs(cmd, args)
		body, err := createBody(cmd)
		if err != nil {
			return err
		}
		payload, err := json.Marshal(body)
		if err != nil {
			return err
		}
		call := func(ctx context.Context) ([]byte, int, error) {
			r, err := api.Request().AiRouterCreateAIRouterAPIKeyV1WithBodyWithResponse(ctx, "application/json", bytes.NewReader(payload))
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
	utils.RegisterArgs(CreateCmd)
	CreateCmd.Flags().StringSliceP("blocked-models", "", nil, "Model codes this key cannot call, from the AI Router model catalog")
	CreateCmd.Flags().Float64P("budget-daily", "", 0, "Daily spend cap in credits (1 credit = $0.01), at most 10 decimal places. `0` or `null` means unlimited, otherwise at least 1")
	CreateCmd.Flags().Float64P("budget-monthly", "", 0, "Monthly spend cap in credits (1 credit = $0.01), at most 10 decimal places. `0` or `null` means unlimited, otherwise at least 1")
	CreateCmd.Flags().StringP("expires-at", "", "", "When the key stops working, in the future and no later than 2038-01-19T03:14:07Z. `null` means it never expires")
	CreateCmd.Flags().BoolP("is-strict-parameter-mode", "", false, "Strip request parameters the model does not support before it is called")
	CreateCmd.Flags().StringP("name", "", "", "API key name")
	CreateCmd.MarkFlagRequired("name")
	CreateCmd.RegisterFlagCompletionFunc("blocked-models", cobra.NoFileCompletions)
	CreateCmd.RegisterFlagCompletionFunc("budget-daily", cobra.NoFileCompletions)
	CreateCmd.RegisterFlagCompletionFunc("budget-monthly", cobra.NoFileCompletions)
	CreateCmd.RegisterFlagCompletionFunc("expires-at", cobra.NoFileCompletions)
	CreateCmd.RegisterFlagCompletionFunc("is-strict-parameter-mode", cobra.FixedCompletions([]cobra.Completion{"true", "false"}, cobra.ShellCompDirectiveNoFileComp))
	CreateCmd.RegisterFlagCompletionFunc("name", cobra.NoFileCompletions)
}

func createBody(cmd *cobra.Command) (map[string]any, error) {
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
	if cmd.Flags().Changed("is-strict-parameter-mode") {
		v, _ := cmd.Flags().GetBool("is-strict-parameter-mode")
		body["is_strict_parameter_mode"] = v
	}
	nameVal, _ := cmd.Flags().GetString("name")
	body["name"] = nameVal
	return body, nil
}
