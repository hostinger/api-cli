package git

import (
	"context"

	"github.com/google/uuid"
	"github.com/hostinger/api-cli/api"
	"github.com/hostinger/api-cli/output"
	"github.com/hostinger/api-cli/site"
	"github.com/hostinger/api-cli/utils"
	"github.com/spf13/cobra"
)

var AutoDeploymentLogsCmd = &cobra.Command{
	Use:     "auto-deployment-logs [domain] <uuid>",
	Short:   "Get Git auto-deployment logs",
	Long:    "Returns the log of a Git auto-deployment from `List Git auto-deployments`. Read it when a\ndeployment failed to see which step broke. `logs` is null when no log is available for the\ndeployment.\n\nReturns 404 when the deployment does not belong to the website. Limited to 30 calls per minute\n(429 above that). To wait for a deployment, poll\n`List Git auto-deployments` and read the log once `state` is `failed`.\n\nThe website can be given as [domain] (the account username is looked up), as <username> <domain>, or left out, in which case it comes from --domain, HOSTINGER_DOMAIN, the .hostinger/site.json written by `hostinger up` or `hostinger link`, the default_domain in the config file, or a prompt when run in a terminal.",
	Example: "  hostinger hosting git auto-deployment-logs mydomain.tld 019da87a-290a-711e-8c46-522c2c20dd4e",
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
		username, domain, args, err := site.Resolve(cmd, args, 1)
		if err != nil {
			return api.CommandError(err)
		}
		call := func(ctx context.Context) ([]byte, int, error) {
			r, err := api.Request().HostingGetGitAutoDeploymentLogsV1WithResponse(ctx, username, domain, uuid.MustParse(args[0]))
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
	utils.RegisterScopedArgs(AutoDeploymentLogsCmd, 2, utils.StringArg("username"), utils.StringArg("domain"), utils.UUIDArg("uuid"))
}
