package orders

import (
	"context"

	"github.com/hostinger/api-cli/api"
	"github.com/hostinger/api-cli/output"
	"github.com/hostinger/api-cli/utils"
	"github.com/spf13/cobra"
)

var ResendDigitalProductsEmailCmd = &cobra.Command{
	Use:               "resend-digital-products-email <store_id> <order_id>",
	Short:             "Resend order digital products email",
	Long:              "Email the customer of one paid order the download links of its digital products again, with fresh\nlinks, to the address on the order and in the language they checked out in. Sends only the digital\nproducts email, never the order confirmation, and cannot send to another address. An email cannot be\nunsent. 409 codes: order_email_missing, order_digital_items_missing, order_not_paid (unpaid,\nrefunded or canceled). 429 order_digital_email_resend_rate_limited: at most 5 resends per order in\n10 minutes; wait instead of retrying. Returns the address the email was sent to. Errors return the\nupstream code in `message`, as `[Ecommerce:<code>] <reason>`.",
	Example:           "  hostinger ecommerce orders resend-digital-products-email store_01J8Z5F8W9K8M4A7B3C2D1E0FG order_01K4A6J01SV40DT2NJM1H4CEV8",
	ValidArgsFunction: cobra.NoFileCompletions,
	RunE: func(cmd *cobra.Command, args []string) error {
		args = utils.PromptedArgs(cmd, args)
		// Last step before the request: every input check has passed. Name
		// the target, which may have come from the link.
		if err := utils.Confirm(cmd, "Resend order digital products email", args); err != nil {
			return err
		}
		call := func(ctx context.Context) ([]byte, int, error) {
			r, err := api.Request().EcommerceResendOrderDigitalProductsEmailV1WithResponse(ctx, args[0], args[1])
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
	utils.RegisterArgs(ResendDigitalProductsEmailCmd, utils.StringArg("store_id"), utils.StringArg("order_id"))
	ResendDigitalProductsEmailCmd.Flags().BoolP("yes", "y", false, "Skip the confirmation prompt")
}
