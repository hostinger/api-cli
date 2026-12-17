package subscriptions

import (
	"bytes"
	"context"
	"encoding/json"

	"github.com/hostinger/api-cli/api"
	"github.com/hostinger/api-cli/output"
	"github.com/hostinger/api-cli/utils"
	"github.com/spf13/cobra"
)

var UpgradeCmd = &cobra.Command{
	Use:     "upgrade <subscription-id>",
	Short:   "Upgrade subscription",
	Long:    "Upgrade a subscription to another plan and charge the difference.\nThis places a real order and charges the payment method. First call the\nupgrade estimate endpoint (#tag/billing-subscriptions) with the same\nrequest, show the customer its `amount_due`, and get their confirmation\nbefore calling.\n\nUse an `item_price_id` from the subscription's `upgrade_prices` in the\nsubscription list endpoint (#tag/billing-subscriptions).\n\nIf no payment method is provided, your default payment method will be used automatically.\n\nThe order uses the plan's standard upgrade price. Personal offers shown\nin hPanel do not apply to upgrades made through the API.\n\nA target plan outside `upgrade_prices`, a cancelled subscription, one with\nunpaid invoices, or an invalid coupon is rejected with `422`.\n\nIf the response is `202 Accepted`, the payment is still being processed and the upgrade will\ncomplete asynchronously once the payment is confirmed.\n\nUse this endpoint to move a subscription to a higher plan.\n\nJSON flags take inline JSON, @file.json, or - to read stdin. Example values:\n\n  --coupons\n    [\n      \"Coupon 3\"\n    ]",
	Example: "  hostinger billing subscriptions upgrade Cxy353Uhl1xC54pG6 --item-price-id hostingercom-vps-kvm4-usd-1m",
	ValidArgsFunction: utils.CompleteArgs(
		&utils.ArgSource{
			Value: "id",
			Fetch: func(ctx context.Context, args []string) ([]byte, int, error) {
				r, err := api.CompletionRequest().BillingGetSubscriptionListV1WithResponse(ctx)
				if err != nil {
					return nil, 0, err
				}
				return r.Body, r.StatusCode(), nil
			},
		},
	),
	RunE: func(cmd *cobra.Command, args []string) error {
		args = utils.PromptedArgs(cmd, args)
		body, err := upgradeBody(cmd)
		if err != nil {
			return err
		}
		payload, err := json.Marshal(body)
		if err != nil {
			return err
		}
		// Last step before the request: every input check has passed. Name
		// the target, which may have come from the link.
		if err := utils.Confirm(cmd, "Upgrade subscription", args); err != nil {
			return err
		}
		call := func(ctx context.Context) ([]byte, int, error) {
			r, err := api.Request().BillingUpgradeSubscriptionV1WithBodyWithResponse(ctx, args[0], "application/json", bytes.NewReader(payload))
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
	utils.RegisterArgs(UpgradeCmd, utils.StringArg("subscription-id"))
	UpgradeCmd.Flags().StringP("coupons", "", "", "Discount coupon codes. At most one, and it must be valid for upgrades (JSON, @file or -; shape in the help above)")
	UpgradeCmd.Flags().StringP("item-price-id", "", "", "Price item ID of the target plan, one of the subscription's `upgrade_prices`")
	UpgradeCmd.Flags().IntP("payment-method-id", "", 0, "Payment method ID, default will be used if not provided")
	UpgradeCmd.Flags().IntP("quantity", "", 0, "Quantity of the target plan. Defaults to 1; it cannot be lower than the current quantity")
	UpgradeCmd.MarkFlagRequired("item-price-id")
	UpgradeCmd.RegisterFlagCompletionFunc("coupons", cobra.FixedCompletions(nil, cobra.ShellCompDirectiveDefault))
	UpgradeCmd.RegisterFlagCompletionFunc("item-price-id", cobra.NoFileCompletions)
	UpgradeCmd.RegisterFlagCompletionFunc("payment-method-id", cobra.NoFileCompletions)
	UpgradeCmd.RegisterFlagCompletionFunc("quantity", cobra.NoFileCompletions)
	UpgradeCmd.Flags().BoolP("yes", "y", false, "Skip the confirmation prompt")
}

func upgradeBody(cmd *cobra.Command) (map[string]any, error) {
	body := map[string]any{}
	if cmd.Flags().Changed("coupons") {
		couponsVal, _ := cmd.Flags().GetString("coupons")
		couponsValJSON, err := utils.JSONValue(couponsVal, "coupons")
		if err != nil {
			return nil, err
		}
		body["coupons"] = couponsValJSON
	}
	itemPriceIdVal, _ := cmd.Flags().GetString("item-price-id")
	body["item_price_id"] = itemPriceIdVal
	if cmd.Flags().Changed("payment-method-id") {
		v, _ := cmd.Flags().GetInt("payment-method-id")
		body["payment_method_id"] = v
	}
	if cmd.Flags().Changed("quantity") {
		v, _ := cmd.Flags().GetInt("quantity")
		body["quantity"] = v
	}
	return body, nil
}
