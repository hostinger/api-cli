package taxes

import (
	"context"

	"github.com/hostinger/api-cli/api"
	"github.com/hostinger/api-cli/output"
	"github.com/hostinger/api-cli/utils"
	"github.com/spf13/cobra"
)

var DeleteTaxRegionCmd = &cobra.Command{
	Use:               "delete-tax-region <store_id> <tax_region_id>",
	Short:             "Delete a tax region",
	Long:              "Delete a tax region and its rate; it cannot be restored. Open checkouts from its countries stop\nbeing taxed until another region covers them. Placed orders keep their tax.",
	Example:           "  hostinger ecommerce taxes delete-tax-region store_01J8Z5F8W9K8M4A7B3C2D1E0FG txreg_01K4A6J01SV40DT2NJM1H4CEV8",
	ValidArgsFunction: cobra.NoFileCompletions,
	RunE: func(cmd *cobra.Command, args []string) error {
		args = utils.PromptedArgs(cmd, args)
		// Last step before the request: every input check has passed. Name
		// the target, which may have come from the link.
		if err := utils.Confirm(cmd, "Delete a tax region", args); err != nil {
			return err
		}
		call := func(ctx context.Context) ([]byte, int, error) {
			r, err := api.Request().EcommerceDeleteATaxRegionV1WithResponse(ctx, args[0], args[1])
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
	utils.RegisterArgs(DeleteTaxRegionCmd, utils.StringArg("store_id"), utils.StringArg("tax_region_id"))
	DeleteTaxRegionCmd.Flags().BoolP("yes", "y", false, "Skip the confirmation prompt")
}
