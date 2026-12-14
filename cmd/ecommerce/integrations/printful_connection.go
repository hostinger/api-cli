package integrations

import (
	"context"

	"github.com/hostinger/api-cli/api"
	"github.com/hostinger/api-cli/output"
	"github.com/hostinger/api-cli/utils"
	"github.com/spf13/cobra"
)

var PrintfulConnectionCmd = &cobra.Command{
	Use:               "printful-connection <store_id>",
	Short:             "Get Printful connection",
	Long:              "Report whether the store is connected to Printful (print on demand) and the product sync status of\neach connection. Printful cannot be connected through the API: when `connected` is false, or a\nconnection has `requires_reauth` true, send the owner `admin_url` to connect or reconnect it in the\nstore admin, then call this again to confirm. Call it after starting a Printful product sync to see\nwhen the sync finished.",
	Example:           "  hostinger ecommerce integrations printful-connection store_01J8Z5F8W9K8M4A7B3C2D1E0FG",
	ValidArgsFunction: cobra.NoFileCompletions,
	RunE: func(cmd *cobra.Command, args []string) error {
		args = utils.PromptedArgs(cmd, args)
		call := func(ctx context.Context) ([]byte, int, error) {
			r, err := api.Request().EcommerceGetPrintfulConnectionV1WithResponse(ctx, args[0])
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
	utils.RegisterArgs(PrintfulConnectionCmd, utils.StringArg("store_id"))
}
