package webhooks

import (
	"context"

	"github.com/hostinger/api-cli/api"
	"github.com/hostinger/api-cli/client"
	"github.com/hostinger/api-cli/output"
	"github.com/hostinger/api-cli/utils"
	"github.com/spf13/cobra"
)

var ListSamplesCmd = &cobra.Command{
	Use:               "list-samples <store_id>",
	Short:             "List ecommerce webhook samples",
	Long:              "Build example events of one type from the store's newest matching orders, fulfillments or products,\nshaped exactly like real deliveries, for setting up an integration. Orders match by state:\n`order.paid` by captured or refunded payment, `order.refunded` by refunded payment,\n`order.cancelled` by cancellation, `order.fulfilled` by fulfilled, shipped or returned fulfillment\nstatus; `fulfillment.cancelled` by cancelled fulfillments; `product.deleted` by deleted products,\nwith only their ID. When nothing matches, returns one static example with this store's ID. Samples\nare unsigned and not stored: nothing is sent, no delivery history is added, and `data` is always\ncomplete.",
	Example:           "  hostinger ecommerce webhooks list-samples store_01J8Z5F8W9K8M4A7B3C2D1E0FG --type order.paid",
	ValidArgsFunction: cobra.NoFileCompletions,
	RunE: func(cmd *cobra.Command, args []string) error {
		args = utils.PromptedArgs(cmd, args)
		if err := utils.EnumCheck(cmd, "type", []string{"order.placed", "order.paid", "order.cancelled", "order.refunded", "order.fulfilled", "fulfillment.created", "fulfillment.updated", "fulfillment.cancelled", "product.created", "product.updated", "product.deleted"}); err != nil {
			return err
		}
		params := listSamplesParams(cmd)
		call := func(ctx context.Context) ([]byte, int, error) {
			r, err := api.Request().EcommerceListEcommerceWebhookSamplesV1WithResponse(ctx, args[0], params)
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
	utils.RegisterArgs(ListSamplesCmd, utils.StringArg("store_id"))
	ListSamplesCmd.Flags().StringP("type", "", "", "Catalog event type to sample. (one of: order.placed, order.paid, order.cancelled, order.refunded, order.fulfilled, fulfillment.created, fulfillment.updated, fulfillment.cancelled, product.created, product.updated, product.deleted)")
	ListSamplesCmd.Flags().IntP("limit", "", 0, "Maximum samples to return (1-10, default 3). The static example is always a single sample.")
	ListSamplesCmd.MarkFlagRequired("type")
	ListSamplesCmd.RegisterFlagCompletionFunc("type", cobra.FixedCompletions([]cobra.Completion{"order.placed", "order.paid", "order.cancelled", "order.refunded", "order.fulfilled", "fulfillment.created", "fulfillment.updated", "fulfillment.cancelled", "product.created", "product.updated", "product.deleted"}, cobra.ShellCompDirectiveNoFileComp))
	ListSamplesCmd.RegisterFlagCompletionFunc("limit", cobra.NoFileCompletions)
}

func listSamplesParams(cmd *cobra.Command) *client.EcommerceListEcommerceWebhookSamplesV1Params {
	params := &client.EcommerceListEcommerceWebhookSamplesV1Params{}
	typeVal, _ := cmd.Flags().GetString("type")
	params.Type = client.EcommerceListEcommerceWebhookSamplesV1ParamsType(typeVal)
	if cmd.Flags().Changed("limit") {
		v, _ := cmd.Flags().GetInt("limit")
		params.Limit = &v
	}
	return params
}
