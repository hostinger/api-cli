package websites

import (
	"context"

	"github.com/hostinger/api-cli/api"
	"github.com/hostinger/api-cli/client"
	"github.com/hostinger/api-cli/output"
	"github.com/hostinger/api-cli/site"
	"github.com/hostinger/api-cli/utils"
	"github.com/spf13/cobra"
)

var ErrorLogsCmd = &cobra.Command{
	Use:     "error-logs [domain]",
	Short:   "Get website error logs",
	Long:    "Returns the most recent lines of the website's web server error log, such as PHP errors and\nfailed requests, most recent last. Use it to find out why a website answers with an error,\nfor example HTTP 500.\n\n`limit` counts lines, and one PHP fatal error takes four of them. A website with nothing\nlogged returns an empty `logs` list. PHP errors are logged only while the `log_errors` PHP\noption of the website is on; turn it on by sending `{\"options\": {\"log_errors\": \"On\"}}` to\nPATCH /api/hosting/v1/accounts/{username}/websites/{domain}/php/options.\n\nLines are returned as logged and can hold visitor IP addresses and request paths.\n\nThe website can be given as [domain] (the account username is looked up), as <username> <domain>, or left out, in which case it comes from --domain, HOSTINGER_DOMAIN, the .hostinger/site.json written by `hostinger up` or `hostinger link`, the default_domain in the config file, or a prompt when run in a terminal.",
	Example: "  hostinger hosting websites error-logs mydomain.tld",
	ValidArgsFunction: utils.CompleteArgs(&utils.ArgSource{
		Value: "domain",
		Fetch: func(ctx context.Context, args []string) ([]byte, int, error) {
			r, err := api.CompletionRequest().HostingListWebsitesV1WithResponse(ctx, nil)
			if err != nil {
				return nil, 0, err
			}
			return r.Body, r.StatusCode(), nil
		},
	}),
	RunE: func(cmd *cobra.Command, args []string) error {
		args = utils.PromptedArgs(cmd, args)
		username, domain, args, err := site.Resolve(cmd, args, 0)
		if err != nil {
			return api.CommandError(err)
		}
		params := errorLogsParams(cmd)
		call := func(ctx context.Context) ([]byte, int, error) {
			r, err := api.Request().HostingGetWebsiteErrorLogsV1WithResponse(ctx, username, domain, params)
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
	utils.RegisterScopedArgs(ErrorLogsCmd, 2, utils.StringArg("username"), utils.StringArg("domain"))
	ErrorLogsCmd.Flags().IntP("limit", "", 100, "How many of the most recent lines to return.")
	ErrorLogsCmd.RegisterFlagCompletionFunc("limit", cobra.NoFileCompletions)
}

func errorLogsParams(cmd *cobra.Command) *client.HostingGetWebsiteErrorLogsV1Params {
	params := &client.HostingGetWebsiteErrorLogsV1Params{}
	if cmd.Flags().Changed("limit") {
		v, _ := cmd.Flags().GetInt("limit")
		params.Limit = &v
	}
	return params
}
