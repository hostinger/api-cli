package budget

import (
	"context"

	"github.com/hostinger/api-cli/api"
	"github.com/hostinger/api-cli/output"
	"github.com/hostinger/api-cli/utils"
	"github.com/spf13/cobra"
)

var GetCmd = &cobra.Command{
	Use:               "get",
	Short:             "Get AI Router account budget",
	Long:              "Retrieve the account-wide daily and monthly spend caps in credits (1 credit = $0.01). They apply to all\nAPI keys together, on top of each key's own caps.\n\nReturns 404 until the account has created its first API key.\n\nUse this endpoint to check how much the account can spend through the AI Router.",
	Example:           "  hostinger ai-router budget get",
	ValidArgsFunction: cobra.NoFileCompletions,
	RunE: func(cmd *cobra.Command, args []string) error {
		args = utils.PromptedArgs(cmd, args)
		call := func(ctx context.Context) ([]byte, int, error) {
			r, err := api.Request().AiRouterGetAIRouterAccountBudgetV1WithResponse(ctx)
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
	utils.RegisterArgs(GetCmd)
}
