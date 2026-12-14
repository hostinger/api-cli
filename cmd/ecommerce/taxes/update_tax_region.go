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

var UpdateTaxRegionCmd = &cobra.Command{
	Use:               "update-tax-region <store_id> <tax_region_id>",
	Short:             "Update a tax region",
	Long:              "Rename a tax region and replace its countries. `countries` replaces the saved list: a country or\nprovince left out is removed from the region and its shoppers stop paying tax until another region\ncovers it. Read the region first and send its full list with the change applied. The region's tax\nrate is kept. Errors return the upstream code in `message`, as `[Ecommerce:<code>] <reason>`.\n\nJSON flags take inline JSON, @file.json, or - to read stdin. Example values:\n\n  --countries\n    [\n      {\n        \"country_code\": \"us\",\n        \"provinces\": [\n          \"us-ca\"\n        ]\n      }\n    ]",
	Example:           "  hostinger ecommerce taxes update-tax-region store_01J8Z5F8W9K8M4A7B3C2D1E0FG txreg_01K4A6J01SV40DT2NJM1H4CEV8 --countries '[{\"country_code\":\"us\",\"provinces\":[\"us-ca\"]}]'",
	ValidArgsFunction: cobra.NoFileCompletions,
	RunE: func(cmd *cobra.Command, args []string) error {
		args = utils.PromptedArgs(cmd, args)
		body, err := updateTaxRegionBody(cmd)
		if err != nil {
			return err
		}
		payload, err := json.Marshal(body)
		if err != nil {
			return err
		}
		call := func(ctx context.Context) ([]byte, int, error) {
			r, err := api.Request().EcommerceUpdateATaxRegionV1WithBodyWithResponse(ctx, args[0], args[1], "application/json", bytes.NewReader(payload))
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
	utils.RegisterArgs(UpdateTaxRegionCmd, utils.StringArg("store_id"), utils.StringArg("tax_region_id"))
	UpdateTaxRegionCmd.Flags().StringP("countries", "", "", "The full country list for the region. It replaces the saved list, so include every country to keep. (JSON, @file or -; shape in the help above)")
	UpdateTaxRegionCmd.Flags().StringP("name", "", "", "The region name the store owner sees. Omit to keep it.")
	UpdateTaxRegionCmd.MarkFlagRequired("countries")
	UpdateTaxRegionCmd.RegisterFlagCompletionFunc("countries", cobra.FixedCompletions(nil, cobra.ShellCompDirectiveDefault))
	UpdateTaxRegionCmd.RegisterFlagCompletionFunc("name", cobra.NoFileCompletions)
}

func updateTaxRegionBody(cmd *cobra.Command) (map[string]any, error) {
	body := map[string]any{}
	countriesVal, _ := cmd.Flags().GetString("countries")
	countriesValJSON, err := utils.JSONValue(countriesVal, "countries")
	if err != nil {
		return nil, err
	}
	body["countries"] = countriesValJSON
	if cmd.Flags().Changed("name") {
		v, _ := cmd.Flags().GetString("name")
		body["name"] = v
	}
	return body, nil
}
