package integrations

import (
	"context"

	"github.com/hostinger/api-cli/api"
	"github.com/hostinger/api-cli/output"
	"github.com/hostinger/api-cli/utils"
	"github.com/spf13/cobra"
)

var SyncProductsFromPrintfulCmd = &cobra.Command{
	Use:               "sync-products-from-printful <store_id>",
	Short:             "Sync products from Printful",
	Long:              "Start a background sync of the products Printful still lists for the store. New products are added\nas active until the store reaches its plan's product limit (the rest are skipped), and are skipped\naltogether when the plan does not allow print-on-demand products. Changed products are updated, and\nvariants removed from a listed product are deleted (the product too once no variants are left). It\nreturns at once; get the Printful connection to see when it finished. 400 `printful_not_connected`:\nPrintful is not connected. 400 `printful_reauth_required`: Printful rejected the connection; send\nthe owner `admin_url` from the Printful connection to reconnect it. 409 `printful_sync_in_progress`:\na sync is already running. Errors return the upstream code in `message`, as `[Ecommerce:<code>]\n<reason>`.",
	Example:           "  hostinger ecommerce integrations sync-products-from-printful store_01J8Z5F8W9K8M4A7B3C2D1E0FG",
	ValidArgsFunction: cobra.NoFileCompletions,
	RunE: func(cmd *cobra.Command, args []string) error {
		args = utils.PromptedArgs(cmd, args)
		call := func(ctx context.Context) ([]byte, int, error) {
			r, err := api.Request().EcommerceSyncProductsFromPrintfulV1WithResponse(ctx, args[0])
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
	utils.RegisterArgs(SyncProductsFromPrintfulCmd, utils.StringArg("store_id"))
}
