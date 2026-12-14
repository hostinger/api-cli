package stores

import (
	"bytes"
	"context"
	"encoding/json"

	"github.com/hostinger/api-cli/api"
	"github.com/hostinger/api-cli/output"
	"github.com/hostinger/api-cli/utils"
	"github.com/spf13/cobra"
)

var UpdateSettingsCmd = &cobra.Command{
	Use:               "update-settings <store_id>",
	Short:             "Update store settings",
	Long:              "Change the store's legal company name, contact email, language, business address, invoice logo or\nmeasurement system. Send at least one field; omitted fields keep their values. In `company_address`\nonly the sent fields change, and null clears one. The store name (rename the store instead) and the\nstore country cannot be changed here. The contact email receives order notifications and is shown to\nshoppers. Returns the store details after the change. 400: the logo is not an image on the store\nCDN, the email is refused, or the store has no contact email yet and none was sent. 403: delegated\naccess cannot change store details. Errors return the upstream code in `message`, as\n`[Ecommerce:<code>] <reason>`.\n\nJSON flags take inline JSON, @file.json, or - to read stdin. Example values:\n\n  --company-address\n    {\n      \"address_1\": \"1 Main St\",\n      \"city\": \"Vilnius\",\n      \"phone\": \"+37060000000\",\n      \"postal_code\": \"01100\",\n      \"province_code\": \"string\"\n    }",
	Example:           "  hostinger ecommerce stores update-settings store_01J8Z5F8W9K8M4A7B3C2D1E0FG",
	ValidArgsFunction: cobra.NoFileCompletions,
	RunE: func(cmd *cobra.Command, args []string) error {
		args = utils.PromptedArgs(cmd, args)
		if err := utils.EnumCheck(cmd, "measurement-system", []string{"metric", "imperial"}); err != nil {
			return err
		}
		body, err := updateSettingsBody(cmd)
		if err != nil {
			return err
		}
		payload, err := json.Marshal(body)
		if err != nil {
			return err
		}
		call := func(ctx context.Context) ([]byte, int, error) {
			r, err := api.Request().EcommerceUpdateStoreSettingsV1WithBodyWithResponse(ctx, args[0], "application/json", bytes.NewReader(payload))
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
	utils.RegisterArgs(UpdateSettingsCmd, utils.StringArg("store_id"))
	UpdateSettingsCmd.Flags().StringP("company-address", "", "", "Business address fields to change; omitted fields keep their values, null clears one. The country cannot be changed. (JSON, @file or -; shape in the help above)")
	UpdateSettingsCmd.Flags().StringP("company-email", "", "", "Store contact email. Order notifications go to it and shoppers see it.")
	UpdateSettingsCmd.Flags().StringP("company-name", "", "", "Legal company name printed on invoices.")
	UpdateSettingsCmd.Flags().StringP("invoice-logo-url", "", "", "Logo URL: an https image already on the store CDN. Send null or an empty string to remove the logo.")
	UpdateSettingsCmd.Flags().StringP("language", "", "", "Store language: a code as returned (e.g. `EN`, `SA`) or a lowercase ISO 639-1 code, e.g. `ar` (Arabic, saved as `SA`).")
	UpdateSettingsCmd.Flags().StringP("measurement-system", "", "", "Unit system for product weights and dimensions. (one of: metric, imperial)")
	UpdateSettingsCmd.RegisterFlagCompletionFunc("company-address", cobra.FixedCompletions(nil, cobra.ShellCompDirectiveDefault))
	UpdateSettingsCmd.RegisterFlagCompletionFunc("company-email", cobra.NoFileCompletions)
	UpdateSettingsCmd.RegisterFlagCompletionFunc("company-name", cobra.NoFileCompletions)
	UpdateSettingsCmd.RegisterFlagCompletionFunc("invoice-logo-url", cobra.NoFileCompletions)
	UpdateSettingsCmd.RegisterFlagCompletionFunc("language", cobra.NoFileCompletions)
	UpdateSettingsCmd.RegisterFlagCompletionFunc("measurement-system", cobra.FixedCompletions([]cobra.Completion{"metric", "imperial"}, cobra.ShellCompDirectiveNoFileComp))
}

func updateSettingsBody(cmd *cobra.Command) (map[string]any, error) {
	body := map[string]any{}
	if cmd.Flags().Changed("company-address") {
		companyAddressVal, _ := cmd.Flags().GetString("company-address")
		companyAddressValJSON, err := utils.JSONValue(companyAddressVal, "company-address")
		if err != nil {
			return nil, err
		}
		body["company_address"] = companyAddressValJSON
	}
	if cmd.Flags().Changed("company-email") {
		v, _ := cmd.Flags().GetString("company-email")
		body["company_email"] = v
	}
	if cmd.Flags().Changed("company-name") {
		v, _ := cmd.Flags().GetString("company-name")
		body["company_name"] = v
	}
	if cmd.Flags().Changed("invoice-logo-url") {
		v, _ := cmd.Flags().GetString("invoice-logo-url")
		body["invoice_logo_url"] = v
	}
	if cmd.Flags().Changed("language") {
		v, _ := cmd.Flags().GetString("language")
		body["language"] = v
	}
	if cmd.Flags().Changed("measurement-system") {
		v, _ := cmd.Flags().GetString("measurement-system")
		body["measurement_system"] = v
	}
	return body, nil
}
