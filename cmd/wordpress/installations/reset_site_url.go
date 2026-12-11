package installations

import (
	"context"

	"github.com/hostinger/api-cli/api"
	"github.com/hostinger/api-cli/output"
	"github.com/hostinger/api-cli/site"
	"github.com/hostinger/api-cli/utils"
	"github.com/spf13/cobra"
)

var ResetSiteUrlCmd = &cobra.Command{
	Use:     "reset-site-url [username] <software>",
	Short:   "Reset WordPress site URL",
	Long:    "Resets the site URL of the WordPress installation: `site_url` and `home` are set to the\ndomain and directory the installation is registered on. Use it when the site still links to\nanother domain, for example after a domain change or a migration. It cannot be undone, so do\nnot reset a site that is deliberately served from another domain. A disabled (suspended)\naccount is refused.\n\nWhen the old address is on another domain, it is also replaced across the database of the\nsite. When the old address is on the domain of the installation and only its directory\ndiffers, the database content is left as it is. Nothing changes when neither of the two\nvalues is a valid URL.\n\nThe request is accepted and the reset runs afterwards; no result is returned. Confirm it\nafter a minute or two with GET /api/hosting/v1/accounts/{username}/wordpress/{software}/site-url:\n`site_url` and `home` then hold the domain and directory of the installation. If they have\nnot changed after a few minutes, the reset did not apply and can be run again. That\noperation confirms the two values only: the database content is replaced after them and the\noutcome of that replacement is not reported.\n\nProvide the WordPress installation (software) identifier in the path. It can be obtained\nfrom GET /api/hosting/v1/wordpress/installations (the `id` field).\n\nThe hosting account can be given as [username] or left out, in which case it comes from --username, HOSTINGER_USERNAME, the website named by --domain or HOSTINGER_DOMAIN, the .hostinger/site.json written by `hostinger up` or `hostinger link`, default_domain in the config file, or a prompt when run in a terminal.",
	Example: "  hostinger wordpress installations reset-site-url u123456789 1232456789",
	ValidArgsFunction: utils.CompleteArgs(&utils.ArgSource{
		Value: "username",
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
		username, args, err := site.ResolveUsername(cmd, args, 1)
		if err != nil {
			return api.CommandError(err)
		}
		// Last step before the request: every input check has passed. Name
		// the target, which may have come from the link.
		if err := utils.ConfirmScoped(cmd, "Reset WordPress site URL", append([]string{username}, args...), typed); err != nil {
			return err
		}
		call := func(ctx context.Context) ([]byte, int, error) {
			r, err := api.Request().HostingResetWordPressSiteURLV1WithResponse(ctx, username, args[0])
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
	utils.RegisterScopedArgs(ResetSiteUrlCmd, 1, utils.StringArg("username"), utils.StringArg("software"))
	ResetSiteUrlCmd.Flags().BoolP("yes", "y", false, "Skip the confirmation prompt")
}
