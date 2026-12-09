package usage

import (
	"context"

	"github.com/hostinger/api-cli/api"
	"github.com/hostinger/api-cli/client"
	"github.com/hostinger/api-cli/output"
	"github.com/hostinger/api-cli/utils"
	"github.com/spf13/cobra"
)

var ApiKeyCmd = &cobra.Command{
	Use:               "api-key <key-id>",
	Short:             "Get AI Router API key usage",
	Long:              "Retrieve AI Router usage of a specified API key over a trailing period: requests, errors, token counts,\naverage latency and credits charged (1 credit = $0.01). The response holds totals for the period and\nhourly or daily buckets, each broken down per model.\n\nUse this endpoint to see what a single application or teammate spends through its key.",
	Example:           "  hostinger ai-router usage api-key 42",
	ValidArgsFunction: cobra.NoFileCompletions,
	RunE: func(cmd *cobra.Command, args []string) error {
		args = utils.PromptedArgs(cmd, args)
		if err := utils.EnumCheck(cmd, "period", []string{"1h", "24h", "7d", "30d"}); err != nil {
			return err
		}
		params := apiKeyParams(cmd)
		call := func(ctx context.Context) ([]byte, int, error) {
			r, err := api.Request().AiRouterGetAIRouterAPIKeyUsageV1WithResponse(ctx, utils.StringToInt(args[0]), params)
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
	utils.RegisterArgs(ApiKeyCmd, utils.IntArg("key-id"))
	ApiKeyCmd.Flags().StringP("period", "", "24h", "Trailing time range ending now: `1h` or `24h` (hourly buckets), `7d` or `30d` (daily buckets) (one of: 1h, 24h, 7d, 30d)")
	ApiKeyCmd.RegisterFlagCompletionFunc("period", cobra.FixedCompletions([]cobra.Completion{"1h", "24h", "7d", "30d"}, cobra.ShellCompDirectiveNoFileComp))
}

func apiKeyParams(cmd *cobra.Command) *client.AiRouterGetAIRouterAPIKeyUsageV1Params {
	params := &client.AiRouterGetAIRouterAPIKeyUsageV1Params{}
	if cmd.Flags().Changed("period") {
		v, _ := cmd.Flags().GetString("period")
		e := client.AiRouterGetAIRouterAPIKeyUsageV1ParamsPeriod(v)
		params.Period = &e
	}
	return params
}
