package domains

import (
	"context"

	"github.com/hostinger/api-cli/api"
	"github.com/hostinger/api-cli/output"
	"github.com/hostinger/api-cli/site"
	"github.com/hostinger/api-cli/utils"
	"github.com/spf13/cobra"
)

var DeleteWebsiteSubdomainCmd = &cobra.Command{
	Use:     "delete-website-subdomain [domain] <subdomain>",
	Short:   "Delete website subdomain",
	Long:    "Delete an existing subdomain from the selected website.\n\nUse this endpoint to remove subdomains that are no longer needed.\n\nThis operation is asynchronous: the 202 response means the deletion is queued, not\nfinished, and returns a `job_id`. Poll GET /api/hosting/v1/jobs/{job_id} every few\nseconds until `status` is `succeeded`, or `failed` with the reason in\n`error.message`.\n\nReturns 409 with a `job_id` while a deletion of the same subdomain is already\nqueued or running. Poll that job until it finishes, then retry the request.\n\nDeleting a subdomain that does not exist also ends as `succeeded`. Check\nList website subdomains first if the name may be wrong.\n\nThe website can be given as [domain] (the account username is looked up), as <username> <domain>, or left out, in which case it comes from --domain, HOSTINGER_DOMAIN, the .hostinger/site.json written by `hostinger up` or `hostinger link`, the default_domain in the config file, or a prompt when run in a terminal.",
	Example: "  hostinger hosting domains delete-website-subdomain mydomain.tld blog",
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
		// A destructive command acts without a question only on a target that was typed.
		typed := len(args) > 1
		username, domain, args, err := site.Resolve(cmd, args, 1)
		if err != nil {
			return api.CommandError(err)
		}
		// Last step before the request: every input check has passed. Name
		// the target, which may have come from the link.
		if err := utils.ConfirmScoped(cmd, "Delete website subdomain", append([]string{domain}, args...), typed); err != nil {
			return err
		}
		call := func(ctx context.Context) ([]byte, int, error) {
			r, err := api.Request().HostingDeleteWebsiteSubdomainV2WithResponse(ctx, username, domain, args[0])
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
	utils.RegisterScopedArgs(DeleteWebsiteSubdomainCmd, 2, utils.StringArg("username"), utils.StringArg("domain"), utils.StringArg("subdomain"))
	DeleteWebsiteSubdomainCmd.Flags().BoolP("yes", "y", false, "Skip the confirmation prompt")
}
