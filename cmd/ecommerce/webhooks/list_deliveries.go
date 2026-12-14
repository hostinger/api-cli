package webhooks

import (
	"context"

	"github.com/hostinger/api-cli/api"
	"github.com/hostinger/api-cli/client"
	"github.com/hostinger/api-cli/output"
	"github.com/hostinger/api-cli/utils"
	"github.com/spf13/cobra"
)

var ListDeliveriesCmd = &cobra.Command{
	Use:               "list-deliveries <store_id> <endpoint_id>",
	Short:             "List ecommerce webhook deliveries",
	Long:              "List an endpoint's deliveries, newest first, with their status, attempt count, latest error and\ncancellation reason. Deliveries are not ordered by event time and may repeat an event for a retry.\nUse it to see whether a receiver got an event and why a delivery failed.",
	Example:           "  hostinger ecommerce webhooks list-deliveries store_01J8Z5F8W9K8M4A7B3C2D1E0FG whep_01J8Z5F8W9K8M4A7B3C2D1E0FG",
	ValidArgsFunction: cobra.NoFileCompletions,
	RunE: func(cmd *cobra.Command, args []string) error {
		args = utils.PromptedArgs(cmd, args)
		params := listDeliveriesParams(cmd)
		call := func(ctx context.Context) ([]byte, int, error) {
			r, err := api.Request().EcommerceListEcommerceWebhookDeliveriesV1WithResponse(ctx, args[0], args[1], params)
			if err != nil {
				return nil, 0, err
			}
			return r.Body, r.StatusCode(), nil
		}
		if all, _ := cmd.Flags().GetBool("all"); all {
			call = utils.AllPages(call, func(page int) { params.Page = &page })
		}
		respBody, status, err := call(cmd.Context())
		if err != nil {
			return err
		}
		return output.Format(cmd, respBody, status)
	},
}

func init() {
	utils.RegisterArgs(ListDeliveriesCmd, utils.StringArg("store_id"), utils.StringArg("endpoint_id"))
	ListDeliveriesCmd.Flags().IntP("page", "", 0, "Page number")
	ListDeliveriesCmd.RegisterFlagCompletionFunc("page", cobra.NoFileCompletions)
	ListDeliveriesCmd.Flags().Bool("all", false, "Fetch every page and print all items")
	ListDeliveriesCmd.MarkFlagsMutuallyExclusive("all", "page")
}

func listDeliveriesParams(cmd *cobra.Command) *client.EcommerceListEcommerceWebhookDeliveriesV1Params {
	params := &client.EcommerceListEcommerceWebhookDeliveriesV1Params{}
	if cmd.Flags().Changed("page") {
		v, _ := cmd.Flags().GetInt("page")
		params.Page = &v
	}
	return params
}
