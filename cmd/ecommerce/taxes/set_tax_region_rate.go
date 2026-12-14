package taxes

import (
	"bytes"
	"context"
	"encoding/json"

	"github.com/hostinger/api-cli/api"
	"github.com/hostinger/api-cli/output"
	"github.com/hostinger/api-cli/utils"
	"github.com/spf13/cobra"
)

var SetTaxRegionRateCmd = &cobra.Command{
	Use:               "set-tax-region-rate <store_id> <tax_region_id>",
	Short:             "Set a tax region rate",
	Long:              "Set the rate shoppers from a tax region pay. A region has one rate: this creates it when the region\nhas none and otherwise replaces its code and rate. Open checkouts pick up the new rate when their\nitems, address, discounts or shipping change; placed orders keep their tax. To stop charging tax in\na region, delete it. 409 tax_region_has_multiple_tax_rates: the region already has more than one\nrate; delete and recreate it. Errors return the upstream code in `message`, as `[Ecommerce:<code>]\n<reason>`.",
	Example:           "  hostinger ecommerce taxes set-tax-region-rate store_01J8Z5F8W9K8M4A7B3C2D1E0FG txreg_01K4A6J01SV40DT2NJM1H4CEV8 --code VAT --rate 21",
	ValidArgsFunction: cobra.NoFileCompletions,
	RunE: func(cmd *cobra.Command, args []string) error {
		args = utils.PromptedArgs(cmd, args)
		body, err := setTaxRegionRateBody(cmd)
		if err != nil {
			return err
		}
		payload, err := json.Marshal(body)
		if err != nil {
			return err
		}
		call := func(ctx context.Context) ([]byte, int, error) {
			r, err := api.Request().EcommerceSetATaxRegionRateV1WithBodyWithResponse(ctx, args[0], args[1], "application/json", bytes.NewReader(payload))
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
	utils.RegisterArgs(SetTaxRegionRateCmd, utils.StringArg("store_id"), utils.StringArg("tax_region_id"))
	SetTaxRegionRateCmd.Flags().StringP("code", "", "", "The tax name shown to shoppers, such as VAT or GST.")
	SetTaxRegionRateCmd.Flags().BoolP("is-applied-to-shipping", "", false, "Whether the rate is also charged on shipping. Omit to keep the current value (false for a new rate).")
	SetTaxRegionRateCmd.Flags().Float64P("rate", "", 0, "The rate as a percentage with at most 3 decimal places; 21 means 21%.")
	SetTaxRegionRateCmd.MarkFlagRequired("code")
	SetTaxRegionRateCmd.MarkFlagRequired("rate")
	SetTaxRegionRateCmd.RegisterFlagCompletionFunc("code", cobra.NoFileCompletions)
	SetTaxRegionRateCmd.RegisterFlagCompletionFunc("is-applied-to-shipping", cobra.FixedCompletions([]cobra.Completion{"true", "false"}, cobra.ShellCompDirectiveNoFileComp))
	SetTaxRegionRateCmd.RegisterFlagCompletionFunc("rate", cobra.NoFileCompletions)
}

func setTaxRegionRateBody(cmd *cobra.Command) (map[string]any, error) {
	body := map[string]any{}
	codeVal, _ := cmd.Flags().GetString("code")
	body["code"] = codeVal
	if cmd.Flags().Changed("is-applied-to-shipping") {
		v, _ := cmd.Flags().GetBool("is-applied-to-shipping")
		body["is_applied_to_shipping"] = v
	}
	rateVal, _ := cmd.Flags().GetFloat64("rate")
	body["rate"] = rateVal
	return body, nil
}
