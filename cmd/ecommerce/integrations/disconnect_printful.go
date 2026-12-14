package integrations

import (
	"context"

	"github.com/hostinger/api-cli/api"
	"github.com/hostinger/api-cli/output"
	"github.com/hostinger/api-cli/utils"
	"github.com/spf13/cobra"
)

var DisconnectPrintfulCmd = &cobra.Command{
	Use:               "disconnect-printful <store_id>",
	Short:             "Disconnect Printful",
	Long:              "Disconnect Printful from the store and permanently delete the store's Printful products, so shoppers\ncan no longer buy them. Orders already placed are kept. Reconnecting in the store admin and syncing\nbrings back only the products that still exist in Printful. Succeeds with `connected: false` also\nwhen the store was not connected. 403: delegated access cannot disconnect Printful.",
	Example:           "  hostinger ecommerce integrations disconnect-printful store_01J8Z5F8W9K8M4A7B3C2D1E0FG",
	ValidArgsFunction: cobra.NoFileCompletions,
	RunE: func(cmd *cobra.Command, args []string) error {
		args = utils.PromptedArgs(cmd, args)
		// Last step before the request: every input check has passed. Name
		// the target, which may have come from the link.
		if err := utils.Confirm(cmd, "Disconnect Printful", args); err != nil {
			return err
		}
		call := func(ctx context.Context) ([]byte, int, error) {
			r, err := api.Request().EcommerceDisconnectPrintfulV1WithResponse(ctx, args[0])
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
	utils.RegisterArgs(DisconnectPrintfulCmd, utils.StringArg("store_id"))
	DisconnectPrintfulCmd.Flags().BoolP("yes", "y", false, "Skip the confirmation prompt")
}
