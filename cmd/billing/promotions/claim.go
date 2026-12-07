package promotions

import (
	"context"

	"github.com/hostinger/api-cli/api"
	"github.com/hostinger/api-cli/output"
	"github.com/hostinger/api-cli/utils"
	"github.com/spf13/cobra"
)

var ClaimCmd = &cobra.Command{
	Use:               "claim <promotion-code>",
	Short:             "Claim promotion",
	Long:              "Claims a promotion for the current account and creates a trial subscription.\nThis creates a real subscription; confirm with the user before calling.\n\nUse a `code` from the claimable promotion list endpoint (#tag/billing-promotions).\nAn invalid, expired or fully redeemed code, or one this account has already claimed\nas many times as the promotion allows, is rejected with `422`.\n\nThe response is the new trial subscription; `trial_ends_at` is when the trial ends.\nIt then also appears in the subscription list endpoint (#tag/billing-subscriptions).\n\nUse this endpoint to start a free trial from a promotion.",
	Example:           "  hostinger billing promotions claim K9OTUCBMLWEE",
	ValidArgsFunction: cobra.NoFileCompletions,
	RunE: func(cmd *cobra.Command, args []string) error {
		args = utils.PromptedArgs(cmd, args)
		call := func(ctx context.Context) ([]byte, int, error) {
			r, err := api.Request().BillingClaimPromotionV1WithResponse(ctx, args[0])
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
	utils.RegisterArgs(ClaimCmd, utils.StringArg("promotion-code"))
}
