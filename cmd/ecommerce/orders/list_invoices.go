package orders

import (
	"context"

	"github.com/hostinger/api-cli/api"
	"github.com/hostinger/api-cli/output"
	"github.com/hostinger/api-cli/utils"
	"github.com/spf13/cobra"
)

var ListInvoicesCmd = &cobra.Command{
	Use:               "list-invoices <store_id> <order_id>",
	Short:             "List order invoices",
	Long:              "List the invoices issued for an order, oldest first, with each one's number, type, issue date and\ncancellation date. An empty list means the order has no invoice yet. Returns no PDF and issues,\ncancels or sends nothing.",
	Example:           "  hostinger ecommerce orders list-invoices store_01J8Z5F8W9K8M4A7B3C2D1E0FG order_01K4A6J01SV40DT2NJM1H4CEV8",
	ValidArgsFunction: cobra.NoFileCompletions,
	RunE: func(cmd *cobra.Command, args []string) error {
		args = utils.PromptedArgs(cmd, args)
		call := func(ctx context.Context) ([]byte, int, error) {
			r, err := api.Request().EcommerceListOrderInvoicesV1WithResponse(ctx, args[0], args[1])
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
	utils.RegisterArgs(ListInvoicesCmd, utils.StringArg("store_id"), utils.StringArg("order_id"))
}
