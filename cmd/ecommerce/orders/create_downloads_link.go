package orders

import (
	"context"

	"github.com/hostinger/api-cli/api"
	"github.com/hostinger/api-cli/output"
	"github.com/hostinger/api-cli/utils"
	"github.com/spf13/cobra"
)

var CreateDownloadsLinkCmd = &cobra.Command{
	Use:               "create-downloads-link <store_id> <order_id>",
	Short:             "Create order downloads link",
	Long:              "Return a link to the buyer's download page for one order with digital products, to see what the\nbuyer sees or to paste into a reply to them. Sends nothing. The page shows the order's real state:\nits files when paid, otherwise that it is not paid, refunded or canceled. Each file's download\nperiod counts from when this link is created. The link works for one year and anyone with it can\ndownload the files. 409 order_digital_items_missing: the order has no digital products. Errors\nreturn the upstream code in `message`, as `[Ecommerce:<code>] <reason>`.",
	Example:           "  hostinger ecommerce orders create-downloads-link store_01J8Z5F8W9K8M4A7B3C2D1E0FG order_01K4A6J01SV40DT2NJM1H4CEV8",
	ValidArgsFunction: cobra.NoFileCompletions,
	RunE: func(cmd *cobra.Command, args []string) error {
		args = utils.PromptedArgs(cmd, args)
		call := func(ctx context.Context) ([]byte, int, error) {
			r, err := api.Request().EcommerceCreateOrderDownloadsLinkV1WithResponse(ctx, args[0], args[1])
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
	utils.RegisterArgs(CreateDownloadsLinkCmd, utils.StringArg("store_id"), utils.StringArg("order_id"))
}
