package orders

import (
	"bytes"
	"context"
	"encoding/json"

	"github.com/hostinger/api-cli/api"
	"github.com/hostinger/api-cli/output"
	"github.com/hostinger/api-cli/utils"
	"github.com/spf13/cobra"
)

var MarkAsRefundedCmd = &cobra.Command{
	Use:               "mark-as-refunded <store_id> <order_id>",
	Short:             "Mark an order as refunded",
	Long:              "Record a refund the store owner already made outside the store. No money moves and no email is sent.\nOnly open manual-payment orders flagged with `metadata.manual_refund_required` and not already\nrefunded are eligible (otherwise 409). Omitting `amount` refunds the remaining balance, or marks the\norder refunded if the balance is zero; on a mixed order with cancelled appointments and active\nlines, an appointment-cancellation flag refunds the cancelled totals less prior refunds, and any\nother flag leaves the order unchanged. A full refund restores stock, discounts and gift card usage.\nAn amount above the refundable balance returns 400. Returns the order summary. Errors return the\nupstream code in `message`, as `[Ecommerce:<code>] <reason>`.",
	Example:           "  hostinger ecommerce orders mark-as-refunded store_01J8Z5F8W9K8M4A7B3C2D1E0FG order_01K4A6J01SV40DT2NJM1H4CEV8",
	ValidArgsFunction: cobra.NoFileCompletions,
	RunE: func(cmd *cobra.Command, args []string) error {
		args = utils.PromptedArgs(cmd, args)
		body, err := markAsRefundedBody(cmd)
		if err != nil {
			return err
		}
		payload, err := json.Marshal(body)
		if err != nil {
			return err
		}
		call := func(ctx context.Context) ([]byte, int, error) {
			r, err := api.Request().EcommerceMarkAnOrderAsRefundedV1WithBodyWithResponse(ctx, args[0], args[1], "application/json", bytes.NewReader(payload))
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
	utils.RegisterArgs(MarkAsRefundedCmd, utils.StringArg("store_id"), utils.StringArg("order_id"))
	MarkAsRefundedCmd.Flags().IntP("amount", "", 0, "Amount already refunded, in the smallest currency unit. Omit to refund the remaining balance (see the operation description for mixed orders).")
	MarkAsRefundedCmd.RegisterFlagCompletionFunc("amount", cobra.NoFileCompletions)
}

func markAsRefundedBody(cmd *cobra.Command) (map[string]any, error) {
	body := map[string]any{}
	if cmd.Flags().Changed("amount") {
		v, _ := cmd.Flags().GetInt("amount")
		body["amount"] = v
	}
	return body, nil
}
