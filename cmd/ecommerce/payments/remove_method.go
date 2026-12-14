package payments

import (
	"context"

	"github.com/hostinger/api-cli/api"
	"github.com/hostinger/api-cli/output"
	"github.com/hostinger/api-cli/utils"
	"github.com/spf13/cobra"
)

var RemoveMethodCmd = &cobra.Command{
	Use:               "remove-method <store_id> <store_payment_provider_id>",
	Short:             "Remove a payment method",
	Long:              "Remove one of the store's payment methods so shoppers can no longer pay with it. A removed gateway\nsuch as Stripe is disconnected and only the owner can reconnect it; a removed manual method loses\nits title and instructions. This cannot be undone. Removing the last method that can take money\nreturns 409; the test method never counts as one. `store_can_take_payments: false` in the response\nmeans the store can no longer take money. 502: a gateway account status could not be read, so\nnothing was removed; retry shortly. Errors return the upstream code in `message`, as\n`[Ecommerce:<code>] <reason>`.",
	Example:           "  hostinger ecommerce payments remove-method store_01J8Z5F8W9K8M4A7B3C2D1E0FG storepp_01J8Z5F8W9K8M4A7B3C2D1E0FG",
	ValidArgsFunction: cobra.NoFileCompletions,
	RunE: func(cmd *cobra.Command, args []string) error {
		args = utils.PromptedArgs(cmd, args)
		// Last step before the request: every input check has passed. Name
		// the target, which may have come from the link.
		if err := utils.Confirm(cmd, "Remove a payment method", args); err != nil {
			return err
		}
		call := func(ctx context.Context) ([]byte, int, error) {
			r, err := api.Request().EcommerceRemoveAPaymentMethodV1WithResponse(ctx, args[0], args[1])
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
	utils.RegisterArgs(RemoveMethodCmd, utils.StringArg("store_id"), utils.StringArg("store_payment_provider_id"))
	RemoveMethodCmd.Flags().BoolP("yes", "y", false, "Skip the confirmation prompt")
}
