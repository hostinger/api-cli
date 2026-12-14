package webhooks

import (
	"context"

	"github.com/hostinger/api-cli/api"
	"github.com/hostinger/api-cli/output"
	"github.com/hostinger/api-cli/utils"
	"github.com/spf13/cobra"
)

var DeliveryCmd = &cobra.Command{
	Use:               "delivery <store_id> <endpoint_id> <delivery_id>",
	Short:             "Get an ecommerce webhook delivery",
	Long:              "Return one delivery with every attempt: receiver status code, duration, the first 2048 bytes of the\nresponse and the failure code. 404 webhook_delivery_not_found. Errors return the upstream code in\n`message`, as `[Ecommerce:<code>] <reason>`.",
	Example:           "  hostinger ecommerce webhooks delivery store_01J8Z5F8W9K8M4A7B3C2D1E0FG whep_01J8Z5F8W9K8M4A7B3C2D1E0FG whdel_01J8Z5F8W9K8M4A7B3C2D1E0FG",
	ValidArgsFunction: cobra.NoFileCompletions,
	RunE: func(cmd *cobra.Command, args []string) error {
		args = utils.PromptedArgs(cmd, args)
		call := func(ctx context.Context) ([]byte, int, error) {
			r, err := api.Request().EcommerceGetAnEcommerceWebhookDeliveryV1WithResponse(ctx, args[0], args[1], args[2])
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
	utils.RegisterArgs(DeliveryCmd, utils.StringArg("store_id"), utils.StringArg("endpoint_id"), utils.StringArg("delivery_id"))
}
