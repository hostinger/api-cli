package payments

import (
	"context"

	"github.com/hostinger/api-cli/api"
	"github.com/hostinger/api-cli/output"
	"github.com/hostinger/api-cli/utils"
	"github.com/spf13/cobra"
)

var DisableTestMethodCmd = &cobra.Command{
	Use:               "disable-test-method <store_id>",
	Short:             "Disable test payment method",
	Long:              "Disable the test payment method so shoppers can no longer place orders without paying. The owner\ncan enable it again in the store admin. 404 when the store has no test payment method.",
	Example:           "  hostinger ecommerce payments disable-test-method store_01J8Z5F8W9K8M4A7B3C2D1E0FG",
	ValidArgsFunction: cobra.NoFileCompletions,
	RunE: func(cmd *cobra.Command, args []string) error {
		args = utils.PromptedArgs(cmd, args)
		// Last step before the request: every input check has passed. Name
		// the target, which may have come from the link.
		if err := utils.Confirm(cmd, "Disable test payment method", args); err != nil {
			return err
		}
		call := func(ctx context.Context) ([]byte, int, error) {
			r, err := api.Request().EcommerceDisableTestPaymentMethodV1WithResponse(ctx, args[0])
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
	utils.RegisterArgs(DisableTestMethodCmd, utils.StringArg("store_id"))
	DisableTestMethodCmd.Flags().BoolP("yes", "y", false, "Skip the confirmation prompt")
}
