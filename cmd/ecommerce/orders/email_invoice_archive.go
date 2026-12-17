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

var EmailInvoiceArchiveCmd = &cobra.Command{
	Use:               "email-invoice-archive <store_id>",
	Short:             "Email invoice archive",
	Long:              "Email the store owner a link to a ZIP of the invoices the store issued from `from` to `to`\n(inclusive days): the stored PDFs, cancellation documents included, and a CSV register with each\ninvoice's buyer and net, tax and gross per tax rate. Returns at once; the emailed link works for 48\nhours. It does not return the archive or the link and emails no one but the owner. A range spans at\nmost 366 days and 10000 invoices. 400 codes: invoice_archive_range_too_long,\ninvoice_archive_no_documents, invoice_archive_too_many_documents. 409 invoice_archive_no_owner_email.\nErrors return the upstream code in `message`, as `[Ecommerce:<code>] <reason>`.",
	Example:           "  hostinger ecommerce orders email-invoice-archive store_01J8Z5F8W9K8M4A7B3C2D1E0FG --from 2026-01-01 --to 2026-03-31",
	ValidArgsFunction: cobra.NoFileCompletions,
	RunE: func(cmd *cobra.Command, args []string) error {
		args = utils.PromptedArgs(cmd, args)
		body, err := emailInvoiceArchiveBody(cmd)
		if err != nil {
			return err
		}
		payload, err := json.Marshal(body)
		if err != nil {
			return err
		}
		// Last step before the request: every input check has passed. Name
		// the target, which may have come from the link.
		if err := utils.Confirm(cmd, "Email invoice archive", args); err != nil {
			return err
		}
		call := func(ctx context.Context) ([]byte, int, error) {
			r, err := api.Request().EcommerceEmailInvoiceArchiveV1WithBodyWithResponse(ctx, args[0], "application/json", bytes.NewReader(payload))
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
	utils.RegisterArgs(EmailInvoiceArchiveCmd, utils.StringArg("store_id"))
	EmailInvoiceArchiveCmd.Flags().StringP("from", "", "", "First day of the range, YYYY-MM-DD, inclusive. The range spans at most 366 days.")
	EmailInvoiceArchiveCmd.Flags().StringP("time-zone", "", "", "IANA time zone the days are counted in. Defaults to the store's time zone, then UTC.")
	EmailInvoiceArchiveCmd.Flags().StringP("to", "", "", "Last day of the range, YYYY-MM-DD, inclusive.")
	EmailInvoiceArchiveCmd.MarkFlagRequired("from")
	EmailInvoiceArchiveCmd.MarkFlagRequired("to")
	EmailInvoiceArchiveCmd.RegisterFlagCompletionFunc("from", cobra.NoFileCompletions)
	EmailInvoiceArchiveCmd.RegisterFlagCompletionFunc("time-zone", cobra.NoFileCompletions)
	EmailInvoiceArchiveCmd.RegisterFlagCompletionFunc("to", cobra.NoFileCompletions)
	EmailInvoiceArchiveCmd.Flags().BoolP("yes", "y", false, "Skip the confirmation prompt")
}

func emailInvoiceArchiveBody(cmd *cobra.Command) (map[string]any, error) {
	body := map[string]any{}
	fromVal, _ := cmd.Flags().GetString("from")
	body["from"] = fromVal
	if cmd.Flags().Changed("time-zone") {
		v, _ := cmd.Flags().GetString("time-zone")
		body["time_zone"] = v
	}
	toVal, _ := cmd.Flags().GetString("to")
	body["to"] = toVal
	return body, nil
}
