package usage

import (
	"context"

	"github.com/hostinger/api-cli/api"
	"github.com/hostinger/api-cli/client"
	"github.com/hostinger/api-cli/output"
	"github.com/hostinger/api-cli/utils"
	"github.com/spf13/cobra"
)

var GetCmd = &cobra.Command{
	Use:               "get",
	Short:             "Get AI Router account usage",
	Long:              "Retrieve AI Router usage of your whole account over a trailing period: requests, errors, token counts,\naverage latency and credits charged (1 credit = $0.01). The response holds totals for the period and\nhourly or daily buckets, each broken down per model.\n\nUse this endpoint to track spending and traffic across all of your API keys.",
	Example:           "  hostinger ai-router usage get",
	ValidArgsFunction: cobra.NoFileCompletions,
	RunE: func(cmd *cobra.Command, args []string) error {
		args = utils.PromptedArgs(cmd, args)
		if err := utils.EnumCheck(cmd, "period", []string{"1h", "24h", "7d", "30d"}); err != nil {
			return err
		}
		params := getParams(cmd)
		call := func(ctx context.Context) ([]byte, int, error) {
			r, err := api.Request().AiRouterGetAIRouterAccountUsageV1WithResponse(ctx, params)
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
	GetCmd.Flags().StringP("period", "", "24h", "Trailing time range ending now: `1h` or `24h` (hourly buckets), `7d` or `30d` (daily buckets) (one of: 1h, 24h, 7d, 30d)")
	GetCmd.RegisterFlagCompletionFunc("period", cobra.FixedCompletions([]cobra.Completion{"1h", "24h", "7d", "30d"}, cobra.ShellCompDirectiveNoFileComp))
}

func getParams(cmd *cobra.Command) *client.AiRouterGetAIRouterAccountUsageV1Params {
	params := &client.AiRouterGetAIRouterAccountUsageV1Params{}
	if cmd.Flags().Changed("period") {
		v, _ := cmd.Flags().GetString("period")
		e := client.AiRouterGetAIRouterAccountUsageV1ParamsPeriod(v)
		params.Period = &e
	}
	return params
}
