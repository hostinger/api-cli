package verifications

import (
	"context"

	"github.com/hostinger/api-cli/api"
	"github.com/hostinger/api-cli/client"
	"github.com/hostinger/api-cli/output"
	"github.com/hostinger/api-cli/utils"
	"github.com/spf13/cobra"
)

var DirectCmd = &cobra.Command{
	Use:               "direct",
	Short:             "Get domain verifications",
	Long:              "Retrieve a list of pending and completed domain verifications.",
	Example:           "  hostinger domains verifications direct --domains value",
	ValidArgsFunction: cobra.NoFileCompletions,
	RunE: func(cmd *cobra.Command, args []string) error {
		args = utils.PromptedArgs(cmd, args)
		params := directParams(cmd)
		call := func(ctx context.Context) ([]byte, int, error) {
			r, err := api.Request().V2GetDomainVerificationsDIRECTWithResponse(ctx, params)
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
	utils.RegisterArgs(DirectCmd)
	DirectCmd.Flags().StringSliceP("domains", "", nil, "Domains to get verification details for, e.g. `domains[]=example.com`.")
	DirectCmd.MarkFlagRequired("domains")
	DirectCmd.RegisterFlagCompletionFunc("domains", cobra.NoFileCompletions)
}

func directParams(cmd *cobra.Command) *client.V2GetDomainVerificationsDIRECTParams {
	params := &client.V2GetDomainVerificationsDIRECTParams{}
	domainsVal, _ := cmd.Flags().GetStringSlice("domains")
	params.Domains = domainsVal
	return params
}
