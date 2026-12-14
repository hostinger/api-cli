package shipping

import (
	"context"

	"github.com/hostinger/api-cli/api"
	"github.com/hostinger/api-cli/output"
	"github.com/hostinger/api-cli/utils"
	"github.com/spf13/cobra"
)

var DeleteRateCmd = &cobra.Command{
	Use:               "delete-rate <store_id> <zone_id> <rate_id>",
	Short:             "Delete a shipping rate",
	Long:              "Remove a rate from a shipping zone so shoppers can no longer pick it at checkout; placed orders keep\ntheir shipping. The removal is permanent. A zone must keep at least one rate: removing its last rate\nreturns 409 shipping_rate_last, so create the replacement rate first. 409\nshipping_rate_provider_managed: the rate belongs to a provider changed only in the store admin.\nErrors return the upstream code in `message`, as `[Ecommerce:<code>] <reason>`.",
	Example:           "  hostinger ecommerce shipping delete-rate store_01J8Z5F8W9K8M4A7B3C2D1E0FG reg_01K4A6J01SV40DT2NJM1H4CEV8 so_01K4A6J01SV40DT2NJM1H4CEV8",
	ValidArgsFunction: cobra.NoFileCompletions,
	RunE: func(cmd *cobra.Command, args []string) error {
		args = utils.PromptedArgs(cmd, args)
		// Last step before the request: every input check has passed. Name
		// the target, which may have come from the link.
		if err := utils.Confirm(cmd, "Delete a shipping rate", args); err != nil {
			return err
		}
		call := func(ctx context.Context) ([]byte, int, error) {
			r, err := api.Request().EcommerceDeleteAShippingRateV1WithResponse(ctx, args[0], args[1], args[2])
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
	utils.RegisterArgs(DeleteRateCmd, utils.StringArg("store_id"), utils.StringArg("zone_id"), utils.StringArg("rate_id"))
	DeleteRateCmd.Flags().BoolP("yes", "y", false, "Skip the confirmation prompt")
}
