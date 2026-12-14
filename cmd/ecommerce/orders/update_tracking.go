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

var UpdateTrackingCmd = &cobra.Command{
	Use:               "update-tracking <store_id> <order_id>",
	Short:             "Update order tracking",
	Long:              "Replace the tracking numbers and URLs of one fulfilment of an order. Use it to add or correct\ntracking after fulfilment instead of cancelling and fulfilling again, which emails the customer a\nsecond shipping confirmation. `tracking` is the complete list: numbers left out are removed. The\ncustomer is emailed the new tracking unless `notify_customer` is false. Omit `fulfillment_id` unless\nthe order has several fulfilments that are not canceled (otherwise 409); take the ID from the order\ndetail `fulfillments`. Tracking that TikTok Shop, Shiprocket, Printful or a bought shipping label\nsupplies cannot be edited (409). Returns the updated order detail. Errors return the upstream code\nin `message`, as `[Ecommerce:<code>] <reason>`.\n\nJSON flags take inline JSON, @file.json, or - to read stdin. Example values:\n\n  --tracking\n    [\n      {\n        \"tracking_number\": \"1Z999AA10123456784\",\n        \"url\": \"https://track.example.com/1Z999AA10123456784\"\n      }\n    ]",
	Example:           "  hostinger ecommerce orders update-tracking store_01J8Z5F8W9K8M4A7B3C2D1E0FG order_01K4A6J01SV40DT2NJM1H4CEV8 --tracking @tracking.json",
	ValidArgsFunction: cobra.NoFileCompletions,
	RunE: func(cmd *cobra.Command, args []string) error {
		args = utils.PromptedArgs(cmd, args)
		body, err := updateTrackingBody(cmd)
		if err != nil {
			return err
		}
		payload, err := json.Marshal(body)
		if err != nil {
			return err
		}
		call := func(ctx context.Context) ([]byte, int, error) {
			r, err := api.Request().EcommerceUpdateOrderTrackingV1WithBodyWithResponse(ctx, args[0], args[1], "application/json", bytes.NewReader(payload))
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
	utils.RegisterArgs(UpdateTrackingCmd, utils.StringArg("store_id"), utils.StringArg("order_id"))
	UpdateTrackingCmd.Flags().StringP("fulfillment-id", "", "", "The fulfilment to update, from the order detail `fulfillments[].id`. Omit when the order has exactly one fulfilment that is not canceled.")
	UpdateTrackingCmd.Flags().BoolP("notify-customer", "", false, "Whether to email the customer about the tracking change. Defaults to true.")
	UpdateTrackingCmd.Flags().StringP("tracking", "", "", "The fulfilment's complete tracking list. It replaces the current one. (JSON, @file or -; shape in the help above)")
	UpdateTrackingCmd.MarkFlagRequired("tracking")
	UpdateTrackingCmd.RegisterFlagCompletionFunc("fulfillment-id", cobra.NoFileCompletions)
	UpdateTrackingCmd.RegisterFlagCompletionFunc("notify-customer", cobra.FixedCompletions([]cobra.Completion{"true", "false"}, cobra.ShellCompDirectiveNoFileComp))
	UpdateTrackingCmd.RegisterFlagCompletionFunc("tracking", cobra.FixedCompletions(nil, cobra.ShellCompDirectiveDefault))
}

func updateTrackingBody(cmd *cobra.Command) (map[string]any, error) {
	body := map[string]any{}
	if cmd.Flags().Changed("fulfillment-id") {
		v, _ := cmd.Flags().GetString("fulfillment-id")
		body["fulfillment_id"] = v
	}
	if cmd.Flags().Changed("notify-customer") {
		v, _ := cmd.Flags().GetBool("notify-customer")
		body["notify_customer"] = v
	}
	trackingVal, _ := cmd.Flags().GetString("tracking")
	trackingValJSON, err := utils.JSONValue(trackingVal, "tracking")
	if err != nil {
		return nil, err
	}
	body["tracking"] = trackingValJSON
	return body, nil
}
