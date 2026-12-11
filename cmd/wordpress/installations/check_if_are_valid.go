package installations

import (
	"bytes"
	"context"
	"encoding/json"

	"github.com/hostinger/api-cli/api"
	"github.com/hostinger/api-cli/output"
	"github.com/hostinger/api-cli/site"
	"github.com/hostinger/api-cli/utils"
	"github.com/spf13/cobra"
)

var CheckIfAreValidCmd = &cobra.Command{
	Use:     "check-if-are-valid [username]",
	Short:   "Check if WordPress installations are valid",
	Long:    "Check whether one or more WordPress installations are valid. An installation\nis valid when WordPress core is intact: its files are present and WordPress\nloads with plugins and themes skipped.\n\nAn error in a plugin or theme does not make an installation invalid, so a\nwebsite that answers with an error can still be valid. To look for such an\nerror, read the website's error log with\nGET /api/hosting/v1/accounts/{username}/websites/{domain}/error-logs.\n\nProvide the WordPress installation (software) identifiers in the body. They\ncan be obtained from GET /api/hosting/v1/wordpress/installations (the `id`\nfield).\n\nThe hosting account can be given as [username] or left out, in which case it comes from --username, HOSTINGER_USERNAME, the website named by --domain or HOSTINGER_DOMAIN, the .hostinger/site.json written by `hostinger up` or `hostinger link`, default_domain in the config file, or a prompt when run in a terminal.",
	Example: "  hostinger wordpress installations check-if-are-valid u123456789 --software-ids 123,456",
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
		username, args, err := site.ResolveUsername(cmd, args, 0)
		if err != nil {
			return api.CommandError(err)
		}
		body, err := checkIfAreValidBody(cmd)
		if err != nil {
			return err
		}
		payload, err := json.Marshal(body)
		if err != nil {
			return err
		}
		call := func(ctx context.Context) ([]byte, int, error) {
			r, err := api.Request().HostingCheckIfWordPressInstallationsAreValidV1WithBodyWithResponse(ctx, username, "application/json", bytes.NewReader(payload))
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
	utils.RegisterScopedArgs(CheckIfAreValidCmd, 1, utils.StringArg("username"))
	CheckIfAreValidCmd.Flags().BoolP("force", "", false, "Run a fresh check of WordPress core instead of using the cached result. Set to true when troubleshooting, because the cached result can be outdated.")
	CheckIfAreValidCmd.Flags().StringSliceP("software-ids", "", nil, "WordPress installation (software) identifiers to check.")
	CheckIfAreValidCmd.MarkFlagRequired("software-ids")
	CheckIfAreValidCmd.RegisterFlagCompletionFunc("force", cobra.FixedCompletions([]cobra.Completion{"true", "false"}, cobra.ShellCompDirectiveNoFileComp))
	CheckIfAreValidCmd.RegisterFlagCompletionFunc("software-ids", cobra.NoFileCompletions)
}

func checkIfAreValidBody(cmd *cobra.Command) (map[string]any, error) {
	body := map[string]any{}
	if cmd.Flags().Changed("force") {
		v, _ := cmd.Flags().GetBool("force")
		body["force"] = v
	}
	softwareIdsVal, _ := cmd.Flags().GetStringSlice("software-ids")
	body["software_ids"] = softwareIdsVal
	return body, nil
}
