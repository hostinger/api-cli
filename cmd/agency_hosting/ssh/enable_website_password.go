package ssh

import (
	"bytes"
	"context"
	"encoding/json"

	"github.com/hostinger/api-cli/api"
	"github.com/hostinger/api-cli/output"
	"github.com/hostinger/api-cli/utils"
	"github.com/spf13/cobra"
)

var EnableWebsitePasswordCmd = &cobra.Command{
	Use:               "enable-website-password <website_uid>",
	Short:             "Enable website SSH password",
	Long:              "Turns on SSH and SFTP password login for the Agency Plan website and sets the password.\nSSH keys keep working alongside it. Confirm with the user before calling it: prefer SSH\nkeys, and ask the user to type the password rather than making one up.\n\nWhether password login is on is `remote_access.ssh.is_password_enabled` of `List Agency Plan websites`.\n\nReturns 422 when the password is too weak or remote access mode is `off`. Returns 403 when\nthe website is suspended or locked.",
	Example:           "  hostinger agency-hosting ssh enable-website-password zpwlGlp19 --password 'Str0ngP@ssword!'",
	ValidArgsFunction: cobra.NoFileCompletions,
	RunE: func(cmd *cobra.Command, args []string) error {
		args = utils.PromptedArgs(cmd, args)
		body, err := enableWebsitePasswordBody(cmd)
		if err != nil {
			return err
		}
		payload, err := json.Marshal(body)
		if err != nil {
			return err
		}
		call := func(ctx context.Context) ([]byte, int, error) {
			r, err := api.Request().AgencyHostingEnableWebsiteSSHPasswordV1WithBodyWithResponse(ctx, args[0], "application/json", bytes.NewReader(payload))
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
	utils.RegisterArgs(EnableWebsitePasswordCmd, utils.StringArg("website_uid"))
	EnableWebsitePasswordCmd.Flags().StringP("password", "", "", "Password for the website's SSH and SFTP user.")
	EnableWebsitePasswordCmd.MarkFlagRequired("password")
	EnableWebsitePasswordCmd.RegisterFlagCompletionFunc("password", cobra.NoFileCompletions)
}

func enableWebsitePasswordBody(cmd *cobra.Command) (map[string]any, error) {
	body := map[string]any{}
	passwordVal, _ := cmd.Flags().GetString("password")
	body["password"] = passwordVal
	return body, nil
}
