package promotions

import (
	"context"

	"github.com/hostinger/api-cli/api"
	"github.com/hostinger/api-cli/output"
	"github.com/hostinger/api-cli/utils"
	"github.com/spf13/cobra"
)

var ClaimableCmd = &cobra.Command{
	Use:               "claimable",
	Short:             "Get claimable promotion list",
	Long:              "Returns trial promotions the current account can claim right now.\nUse the `code` with the claim promotion endpoint (#tag/billing-promotions).\n\nReturns at most 20 promotions, newest first. Each call checks a limited number of promotions,\nso the list can be incomplete, or empty while claimable promotions exist.\n\nUse this endpoint to find free trials available to your account.",
	Example:           "  hostinger billing promotions claimable",
	ValidArgsFunction: cobra.NoFileCompletions,
	RunE: func(cmd *cobra.Command, args []string) error {
		args = utils.PromptedArgs(cmd, args)
		call := func(ctx context.Context) ([]byte, int, error) {
			r, err := api.Request().BillingGetClaimablePromotionListV1WithResponse(ctx)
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
	utils.RegisterArgs(ClaimableCmd)
}
