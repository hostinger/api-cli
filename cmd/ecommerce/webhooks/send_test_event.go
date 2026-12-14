package webhooks

import (
	"bytes"
	"context"
	"encoding/json"

	"github.com/hostinger/api-cli/api"
	"github.com/hostinger/api-cli/output"
	"github.com/hostinger/api-cli/utils"
	"github.com/spf13/cobra"
)

var SendTestEventCmd = &cobra.Command{
	Use:               "send-test-event <store_id> <endpoint_id>",
	Short:             "Send a test ecommerce webhook event",
	Long:              "Send one signed test event with static example content to the endpoint's saved URL and return the\nreceiver's answer with the exact payload sent. This is a real HTTP request that can trigger the\nreceiver's automation. Signed like real deliveries, with every live signing secret. Disabled\nendpoints can be tested; testing never enables an endpoint, changes its health, retries, or adds\ndelivery history. A receiver failure or timeout is reported in `test.error` with status 200. 409\ncodes: webhook_endpoint_revoked, webhook_store_inactive. 429 webhook_test_rate_limited: ten tests\nper endpoint per minute; retry after `Retry-After` seconds. 503 webhook_test_unavailable: retry\nlater. Errors return the upstream code in `message`, as `[Ecommerce:<code>] <reason>`.",
	Example:           "  hostinger ecommerce webhooks send-test-event store_01J8Z5F8W9K8M4A7B3C2D1E0FG whep_01J8Z5F8W9K8M4A7B3C2D1E0FG",
	ValidArgsFunction: cobra.NoFileCompletions,
	RunE: func(cmd *cobra.Command, args []string) error {
		args = utils.PromptedArgs(cmd, args)
		if err := utils.EnumCheck(cmd, "type", []string{"order.placed", "order.paid", "order.cancelled", "order.refunded", "order.fulfilled", "fulfillment.created", "fulfillment.updated", "fulfillment.cancelled", "product.created", "product.updated", "product.deleted"}); err != nil {
			return err
		}
		body, err := sendTestEventBody(cmd)
		if err != nil {
			return err
		}
		payload, err := json.Marshal(body)
		if err != nil {
			return err
		}
		call := func(ctx context.Context) ([]byte, int, error) {
			r, err := api.Request().EcommerceSendATestEcommerceWebhookEventV1WithBodyWithResponse(ctx, args[0], args[1], "application/json", bytes.NewReader(payload))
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
	utils.RegisterArgs(SendTestEventCmd, utils.StringArg("store_id"), utils.StringArg("endpoint_id"))
	SendTestEventCmd.Flags().StringP("type", "", "", "Event type of the test event; any catalog type. Defaults to the endpoint's first subscribed type. (one of: order.placed, order.paid, order.cancelled, order.refunded, order.fulfilled, fulfillment.created, fulfillment.updated, fulfillment.cancelled, product.created, product.updated, product.deleted)")
	SendTestEventCmd.RegisterFlagCompletionFunc("type", cobra.FixedCompletions([]cobra.Completion{"order.placed", "order.paid", "order.cancelled", "order.refunded", "order.fulfilled", "fulfillment.created", "fulfillment.updated", "fulfillment.cancelled", "product.created", "product.updated", "product.deleted"}, cobra.ShellCompDirectiveNoFileComp))
}

func sendTestEventBody(cmd *cobra.Command) (map[string]any, error) {
	body := map[string]any{}
	if cmd.Flags().Changed("type") {
		v, _ := cmd.Flags().GetString("type")
		body["type"] = v
	}
	return body, nil
}
