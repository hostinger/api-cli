package budget

import (
	"bytes"
	"context"
	"encoding/json"

	"github.com/hostinger/api-cli/api"
	"github.com/hostinger/api-cli/output"
	"github.com/hostinger/api-cli/utils"
	"github.com/spf13/cobra"
)

var SetCmd = &cobra.Command{
	Use:               "set",
	Short:             "Set AI Router account budget",
	Long:              "Set the account-wide daily and monthly spend caps in credits (1 credit = $0.01). They apply to all API\nkeys together, on top of each key's own caps.\n\nSend both fields every time: this replaces both caps. Send `0` or `null` to make a cap unlimited.\nThe daily cap must not exceed the monthly cap.\n\nReturns 404 until the account has created its first API key.\n\nUse this endpoint to cap what the whole account can spend through the AI Router.",
	Example:           "  hostinger ai-router budget set --budget-daily 1050 --budget-monthly 10000",
	ValidArgsFunction: cobra.NoFileCompletions,
	RunE: func(cmd *cobra.Command, args []string) error {
		args = utils.PromptedArgs(cmd, args)
		body, err := setBody(cmd)
		if err != nil {
			return err
		}
		payload, err := json.Marshal(body)
		if err != nil {
			return err
		}
		call := func(ctx context.Context) ([]byte, int, error) {
			r, err := api.Request().AiRouterSetAIRouterAccountBudgetV1WithBodyWithResponse(ctx, "application/json", bytes.NewReader(payload))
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
	utils.RegisterArgs(SetCmd)
	SetCmd.Flags().Float64P("budget-daily", "", 0, "Account-wide daily spend cap in credits (1 credit = $0.01), at most 10 decimal places. `0` or `null` means unlimited, otherwise at least 1")
	SetCmd.Flags().Float64P("budget-monthly", "", 0, "Account-wide monthly spend cap in credits (1 credit = $0.01), at most 10 decimal places. `0` or `null` means unlimited, otherwise at least 1. Must not be below `budget_daily`")
	SetCmd.MarkFlagRequired("budget-daily")
	SetCmd.MarkFlagRequired("budget-monthly")
	SetCmd.RegisterFlagCompletionFunc("budget-daily", cobra.NoFileCompletions)
	SetCmd.RegisterFlagCompletionFunc("budget-monthly", cobra.NoFileCompletions)
}

func setBody(cmd *cobra.Command) (map[string]any, error) {
	body := map[string]any{}
	budgetDailyVal, _ := cmd.Flags().GetFloat64("budget-daily")
	body["budget_daily"] = budgetDailyVal
	budgetMonthlyVal, _ := cmd.Flags().GetFloat64("budget-monthly")
	body["budget_monthly"] = budgetMonthlyVal
	return body, nil
}
