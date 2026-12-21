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

var SetWebsiteRemoteAccessCmd = &cobra.Command{
	Use:               "set-website-remote-access <website_uid>",
	Short:             "Set website remote access mode",
	Long:              "Sets how the Agency Plan website can be reached remotely: `off` closes SSH and SFTP,\n`sftp_only` allows file transfer only, and `ssh_and_sftp` allows shell and file transfer.\nUse `off` to close remote access once a deployment is done.\n\nThe current mode is `remote_access.mode` of `List Agency Plan websites`, so you can find\nwebsites left open and close them one by one. Setting the mode a website already has\nsucceeds. Confirm with the user before turning access off, because their own SSH and SFTP\nconnections stop working too. The SSH password setting is kept, so turning remote access\nback on restores it.\n\nReturns 403 when the website is suspended or locked.",
	Example:           "  hostinger agency-hosting ssh set-website-remote-access zpwlGlp19 --mode off",
	ValidArgsFunction: cobra.NoFileCompletions,
	RunE: func(cmd *cobra.Command, args []string) error {
		args = utils.PromptedArgs(cmd, args)
		if err := utils.EnumCheck(cmd, "mode", []string{"off", "sftp_only", "ssh_and_sftp"}); err != nil {
			return err
		}
		body, err := setWebsiteRemoteAccessBody(cmd)
		if err != nil {
			return err
		}
		payload, err := json.Marshal(body)
		if err != nil {
			return err
		}
		call := func(ctx context.Context) ([]byte, int, error) {
			r, err := api.Request().AgencyHostingSetWebsiteRemoteAccessModeV1WithBodyWithResponse(ctx, args[0], "application/json", bytes.NewReader(payload))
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
	utils.RegisterArgs(SetWebsiteRemoteAccessCmd, utils.StringArg("website_uid"))
	SetWebsiteRemoteAccessCmd.Flags().StringP("mode", "", "", "`off` closes SSH and SFTP, `sftp_only` allows file transfer only, `ssh_and_sftp` allows shell and file transfer. (one of: off, sftp_only, ssh_and_sftp)")
	SetWebsiteRemoteAccessCmd.MarkFlagRequired("mode")
	SetWebsiteRemoteAccessCmd.RegisterFlagCompletionFunc("mode", cobra.FixedCompletions([]cobra.Completion{"off", "sftp_only", "ssh_and_sftp"}, cobra.ShellCompDirectiveNoFileComp))
}

func setWebsiteRemoteAccessBody(cmd *cobra.Command) (map[string]any, error) {
	body := map[string]any{}
	modeVal, _ := cmd.Flags().GetString("mode")
	body["mode"] = modeVal
	return body, nil
}
