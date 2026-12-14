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

var EstimateUpgradeCmd = &cobra.Command{
	Use:     "estimate-upgrade <subscription-id>",
	Short:   "Estimate subscription upgrade",
	Long:    "Estimate the price of upgrading a subscription to another plan.\n\nUse an `item_price_id` from the subscription's `upgrade_prices` in the\nsubscription list endpoint (#tag/billing-subscriptions). The estimate\nincludes discounts, the coupon and tax. The credit for the unused time of\nthe current plan is in `credits_applied` for most plans and in `discount`\nfor others; `amount_due` already accounts for it and is what the\nupgrade endpoint (#tag/billing-subscriptions) charges for the same request.\n\nThe estimate uses the plan's standard upgrade price. Personal offers shown\nin hPanel do not apply to upgrades made through the API.\n\nA target plan outside `upgrade_prices`, a cancelled subscription, one with\nunpaid invoices, or an invalid coupon is rejected with `422`.\n\nUse this endpoint to show the customer the price before upgrading.\n\nJSON flags take inline JSON, @file.json, or - to read stdin. Example values:\n\n  --coupons\n    [\n      \"Coupon 3\"\n    ]",
	Example: "  hostinger billing subscriptions estimate-upgrade Cxy353Uhl1xC54pG6 --item-price-id hostingercom-vps-kvm4-usd-1m",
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
		body, err := estimateUpgradeBody(cmd)
		if err != nil {
			return err
		}
		payload, err := json.Marshal(body)
		if err != nil {
			return err
		}
		call := func(ctx context.Context) ([]byte, int, error) {
			r, err := api.Request().BillingEstimateSubscriptionUpgradeV1WithBodyWithResponse(ctx, args[0], "application/json", bytes.NewReader(payload))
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
	utils.RegisterArgs(EstimateUpgradeCmd, utils.StringArg("subscription-id"))
	EstimateUpgradeCmd.Flags().StringP("coupons", "", "", "Discount coupon codes. At most one, and it must be valid for upgrades (JSON, @file or -; shape in the help above)")
	EstimateUpgradeCmd.Flags().StringP("item-price-id", "", "", "Price item ID of the target plan, one of the subscription's `upgrade_prices`")
	EstimateUpgradeCmd.Flags().IntP("quantity", "", 0, "Quantity of the target plan. Defaults to 1; it cannot be lower than the current quantity")
	EstimateUpgradeCmd.MarkFlagRequired("item-price-id")
	EstimateUpgradeCmd.RegisterFlagCompletionFunc("coupons", cobra.FixedCompletions(nil, cobra.ShellCompDirectiveDefault))
	EstimateUpgradeCmd.RegisterFlagCompletionFunc("item-price-id", cobra.NoFileCompletions)
	EstimateUpgradeCmd.RegisterFlagCompletionFunc("quantity", cobra.NoFileCompletions)
}

func estimateUpgradeBody(cmd *cobra.Command) (map[string]any, error) {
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
	if cmd.Flags().Changed("quantity") {
		v, _ := cmd.Flags().GetInt("quantity")
		body["quantity"] = v
	}
	return body, nil
}
