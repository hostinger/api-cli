package ssh

import (
	"context"

	"github.com/hostinger/api-cli/api"
	"github.com/hostinger/api-cli/client"
	"github.com/hostinger/api-cli/output"
	"github.com/hostinger/api-cli/utils"
	"github.com/spf13/cobra"
)

var ListWebsiteKeysCmd = &cobra.Command{
	Use:               "list-website-keys <website_uid>",
	Short:             "List website SSH keys",
	Long:              "Lists the SSH public keys that can connect to the Agency Plan website over SSH and SFTP,\nwith the name, SHA256 fingerprint and `uuid` each key is deleted by. The public key itself\nis never returned.\n\nConnecting with a key also needs remote access to be on: `remote_access.mode` of\n`List Agency Plan websites` must not be `off`.",
	Example:           "  hostinger agency-hosting ssh list-website-keys zpwlGlp19",
	ValidArgsFunction: cobra.NoFileCompletions,
	RunE: func(cmd *cobra.Command, args []string) error {
		args = utils.PromptedArgs(cmd, args)
		params := listWebsiteKeysParams(cmd)
		call := func(ctx context.Context) ([]byte, int, error) {
			r, err := api.Request().AgencyHostingListWebsiteSSHKeysV1WithResponse(ctx, args[0], params)
			if err != nil {
				return nil, 0, err
			}
			return r.Body, r.StatusCode(), nil
		}
		if all, _ := cmd.Flags().GetBool("all"); all {
			call = utils.AllPages(call, func(page int) { params.Page = &page })
		}
		respBody, status, err := call(cmd.Context())
		if err != nil {
			return err
		}
		return output.Format(cmd, respBody, status)
	},
}

func init() {
	utils.RegisterArgs(ListWebsiteKeysCmd, utils.StringArg("website_uid"))
	ListWebsiteKeysCmd.Flags().IntP("page", "", 0, "Page number")
	ListWebsiteKeysCmd.Flags().IntP("per-page", "", 25, "Number of items per page")
	ListWebsiteKeysCmd.RegisterFlagCompletionFunc("page", cobra.NoFileCompletions)
	ListWebsiteKeysCmd.RegisterFlagCompletionFunc("per-page", cobra.NoFileCompletions)
	ListWebsiteKeysCmd.Flags().Bool("all", false, "Fetch every page and print all items")
	ListWebsiteKeysCmd.MarkFlagsMutuallyExclusive("all", "page")
}

func listWebsiteKeysParams(cmd *cobra.Command) *client.AgencyHostingListWebsiteSSHKeysV1Params {
	params := &client.AgencyHostingListWebsiteSSHKeysV1Params{}
	if cmd.Flags().Changed("page") {
		v, _ := cmd.Flags().GetInt("page")
		params.Page = &v
	}
	if cmd.Flags().Changed("per-page") {
		v, _ := cmd.Flags().GetInt("per-page")
		params.PerPage = &v
	}
	return params
}
