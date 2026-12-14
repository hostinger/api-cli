package shipping

import (
	"context"

	"github.com/hostinger/api-cli/api"
	"github.com/hostinger/api-cli/output"
	"github.com/hostinger/api-cli/utils"
	"github.com/spf13/cobra"
)

var DeleteZoneCmd = &cobra.Command{
	Use:               "delete-zone <store_id> <zone_id>",
	Short:             "Delete a shipping zone",
	Long:              "Delete a shipping zone together with all of its rates; they cannot be restored. Shoppers in its\ncountries can no longer check out unless another zone covers them. Placed orders keep their\nshipping. The store's last zone cannot be deleted (409 shipping_zone_last). Deleting an already\ndeleted zone succeeds. To stop shipping to only some countries, update the zone instead. Errors\nreturn the upstream code in `message`, as `[Ecommerce:<code>] <reason>`.",
	Example:           "  hostinger ecommerce shipping delete-zone store_01J8Z5F8W9K8M4A7B3C2D1E0FG reg_01K4A6J01SV40DT2NJM1H4CEV8",
	ValidArgsFunction: cobra.NoFileCompletions,
	RunE: func(cmd *cobra.Command, args []string) error {
		args = utils.PromptedArgs(cmd, args)
		// Last step before the request: every input check has passed. Name
		// the target, which may have come from the link.
		if err := utils.Confirm(cmd, "Delete a shipping zone", args); err != nil {
			return err
		}
		call := func(ctx context.Context) ([]byte, int, error) {
			r, err := api.Request().EcommerceDeleteAShippingZoneV1WithResponse(ctx, args[0], args[1])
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
	utils.RegisterArgs(DeleteZoneCmd, utils.StringArg("store_id"), utils.StringArg("zone_id"))
	DeleteZoneCmd.Flags().BoolP("yes", "y", false, "Skip the confirmation prompt")
}
