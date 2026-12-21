package ssh

import (
	"context"

	"github.com/hostinger/api-cli/api"
	"github.com/hostinger/api-cli/output"
	"github.com/hostinger/api-cli/utils"
	"github.com/spf13/cobra"
)

var DisableWebsitePasswordCmd = &cobra.Command{
	Use:               "disable-website-password <website_uid>",
	Short:             "Disable website SSH password",
	Long:              "Turns off SSH and SFTP password login for the Agency Plan website, so only its SSH keys can\nconnect. Remote access mode is not changed. Confirm with the user before calling it, because\nanyone connecting with the password, including the user, loses access that way.\n\nWhether password login is on is `remote_access.ssh.is_password_enabled` of `List Agency Plan websites`.\n\nReturns 403 when the website is suspended or locked.",
	Example:           "  hostinger agency-hosting ssh disable-website-password zpwlGlp19",
	ValidArgsFunction: cobra.NoFileCompletions,
	RunE: func(cmd *cobra.Command, args []string) error {
		args = utils.PromptedArgs(cmd, args)
		call := func(ctx context.Context) ([]byte, int, error) {
			r, err := api.Request().AgencyHostingDisableWebsiteSSHPasswordV1WithResponse(ctx, args[0])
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
	utils.RegisterArgs(DisableWebsitePasswordCmd, utils.StringArg("website_uid"))
}
