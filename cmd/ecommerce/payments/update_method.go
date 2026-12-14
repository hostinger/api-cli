package payments

import (
	"bytes"
	"context"
	"encoding/json"

	"github.com/hostinger/api-cli/api"
	"github.com/hostinger/api-cli/output"
	"github.com/hostinger/api-cli/utils"
	"github.com/spf13/cobra"
)

var UpdateMethodCmd = &cobra.Command{
	Use:               "update-method <store_id> <store_payment_provider_id>",
	Short:             "Update a payment method",
	Long:              "Change settings on one of the store's payment methods. Send only the fields to change. `title`,\n`description` and `method_type` apply to manual methods only; `express_checkout_enabled` and\n`apple_pay_enabled` apply to Stripe only; any other mix returns 400. Switching express checkout on\nalso switches Apple Pay on, and Apple Pay cannot be on while express checkout is off (409). Apple\nPay shows only on store domains Apple has verified; sending `apple_pay_enabled: true` again\nregisters the domains in `apple_pay.inactive_domains` again. It does not switch a method on or off\nand cannot change gateway credentials or accounts. 502: Stripe could not complete the payment domain\nsetup; retry shortly. Errors return the upstream code in `message`, as `[Ecommerce:<code>]\n<reason>`.",
	Example:           "  hostinger ecommerce payments update-method store_01J8Z5F8W9K8M4A7B3C2D1E0FG storepp_01J8Z5F8W9K8M4A7B3C2D1E0FG",
	ValidArgsFunction: cobra.NoFileCompletions,
	RunE: func(cmd *cobra.Command, args []string) error {
		args = utils.PromptedArgs(cmd, args)
		if err := utils.EnumCheck(cmd, "method-type", []string{"custom", "cash-on-delivery", "bank-deposit-wire-transfer"}); err != nil {
			return err
		}
		body, err := updateMethodBody(cmd)
		if err != nil {
			return err
		}
		payload, err := json.Marshal(body)
		if err != nil {
			return err
		}
		call := func(ctx context.Context) ([]byte, int, error) {
			r, err := api.Request().EcommerceUpdateAPaymentMethodV1WithBodyWithResponse(ctx, args[0], args[1], "application/json", bytes.NewReader(payload))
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
	utils.RegisterArgs(UpdateMethodCmd, utils.StringArg("store_id"), utils.StringArg("store_payment_provider_id"))
	UpdateMethodCmd.Flags().BoolP("apple-pay-enabled", "", false, "Stripe only. Offers Apple Pay among the express checkout wallets; needs express checkout on.")
	UpdateMethodCmd.Flags().StringP("description", "", "", "Instructions shown to shoppers who pick this method, such as bank details. Plain text or simple HTML.")
	UpdateMethodCmd.Flags().BoolP("express-checkout-enabled", "", false, "Stripe only. True shows wallet buttons such as Apple Pay and Google Pay at checkout.")
	UpdateMethodCmd.Flags().StringP("method-type", "", "", "What kind of offline payment this is. (one of: custom, cash-on-delivery, bank-deposit-wire-transfer)")
	UpdateMethodCmd.Flags().StringP("title", "", "", "The name shoppers see at checkout, such as \"Cash on delivery\".")
	UpdateMethodCmd.RegisterFlagCompletionFunc("apple-pay-enabled", cobra.FixedCompletions([]cobra.Completion{"true", "false"}, cobra.ShellCompDirectiveNoFileComp))
	UpdateMethodCmd.RegisterFlagCompletionFunc("description", cobra.NoFileCompletions)
	UpdateMethodCmd.RegisterFlagCompletionFunc("express-checkout-enabled", cobra.FixedCompletions([]cobra.Completion{"true", "false"}, cobra.ShellCompDirectiveNoFileComp))
	UpdateMethodCmd.RegisterFlagCompletionFunc("method-type", cobra.FixedCompletions([]cobra.Completion{"custom", "cash-on-delivery", "bank-deposit-wire-transfer"}, cobra.ShellCompDirectiveNoFileComp))
	UpdateMethodCmd.RegisterFlagCompletionFunc("title", cobra.NoFileCompletions)
}

func updateMethodBody(cmd *cobra.Command) (map[string]any, error) {
	body := map[string]any{}
	if cmd.Flags().Changed("apple-pay-enabled") {
		v, _ := cmd.Flags().GetBool("apple-pay-enabled")
		body["apple_pay_enabled"] = v
	}
	if cmd.Flags().Changed("description") {
		v, _ := cmd.Flags().GetString("description")
		body["description"] = v
	}
	if cmd.Flags().Changed("express-checkout-enabled") {
		v, _ := cmd.Flags().GetBool("express-checkout-enabled")
		body["express_checkout_enabled"] = v
	}
	if cmd.Flags().Changed("method-type") {
		v, _ := cmd.Flags().GetString("method-type")
		body["method_type"] = v
	}
	if cmd.Flags().Changed("title") {
		v, _ := cmd.Flags().GetString("title")
		body["title"] = v
	}
	return body, nil
}
