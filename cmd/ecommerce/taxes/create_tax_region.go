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

var CreateTaxRegionCmd = &cobra.Command{
	Use:               "create-tax-region <store_id>",
	Short:             "Create a tax region",
	Long:              "Create a tax region for countries no other region of the store covers, with codes from the tax\nregion countries list. The region charges no tax until its rate is set. 400: a country not allowed\nin tax regions (tax_region_country_not_allowed), or a country or province already in another region.\nErrors return the upstream code in `message`, as `[Ecommerce:<code>] <reason>`.\n\nJSON flags take inline JSON, @file.json, or - to read stdin. Example values:\n\n  --countries\n    [\n      {\n        \"country_code\": \"us\",\n        \"provinces\": [\n          \"us-ca\"\n        ]\n      }\n    ]",
	Example:           "  hostinger ecommerce taxes create-tax-region store_01J8Z5F8W9K8M4A7B3C2D1E0FG --countries '[{\"country_code\":\"us\",\"provinces\":[\"us-ca\"]}]' --name 'European Union'",
	ValidArgsFunction: cobra.NoFileCompletions,
	RunE: func(cmd *cobra.Command, args []string) error {
		args = utils.PromptedArgs(cmd, args)
		body, err := createTaxRegionBody(cmd)
		if err != nil {
			return err
		}
		payload, err := json.Marshal(body)
		if err != nil {
			return err
		}
		call := func(ctx context.Context) ([]byte, int, error) {
			r, err := api.Request().EcommerceCreateATaxRegionV1WithBodyWithResponse(ctx, args[0], "application/json", bytes.NewReader(payload))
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
	utils.RegisterArgs(CreateTaxRegionCmd, utils.StringArg("store_id"))
	CreateTaxRegionCmd.Flags().StringP("countries", "", "", "The countries in the region, each once. A country or province can be in only one region of the store. (JSON, @file or -; shape in the help above)")
	CreateTaxRegionCmd.Flags().StringP("name", "", "", "The region name the store owner sees.")
	CreateTaxRegionCmd.MarkFlagRequired("countries")
	CreateTaxRegionCmd.MarkFlagRequired("name")
	CreateTaxRegionCmd.RegisterFlagCompletionFunc("countries", cobra.FixedCompletions(nil, cobra.ShellCompDirectiveDefault))
	CreateTaxRegionCmd.RegisterFlagCompletionFunc("name", cobra.NoFileCompletions)
}

func createTaxRegionBody(cmd *cobra.Command) (map[string]any, error) {
	body := map[string]any{}
	countriesVal, _ := cmd.Flags().GetString("countries")
	countriesValJSON, err := utils.JSONValue(countriesVal, "countries")
	if err != nil {
		return nil, err
	}
	body["countries"] = countriesValJSON
	nameVal, _ := cmd.Flags().GetString("name")
	body["name"] = nameVal
	return body, nil
}
