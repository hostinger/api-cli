package websites

import (
	"context"

	"github.com/hostinger/api-cli/api"
	"github.com/hostinger/api-cli/output"
	"github.com/hostinger/api-cli/utils"
	"github.com/spf13/cobra"
)

var DownloadCmd = &cobra.Command{
	Use:               "download <website-id>",
	Short:             "Get website download",
	Long:              "Get the latest project download of a Hostinger AI Builder website started in the last 7 days, whether with the\n`Start website download` tool or from the Hostinger AI Builder editor. `download` is null when there is none.\nCheck its `version` and `backup_id` before giving its link to the user.\\n\nPoll it every 30 seconds or so while `status` is `preparing`.\nWhen `status` is `ready`, give the user the `url` and tell them it needs no login, holds the website's code,\nsecrets and data, and stops working at `expires_at`. Never post the link anywhere public or share it with\nanyone but the user. A coding agent may also download the archive itself to run the project locally.\nWhen `status` is `failed`, tell the user; with `error_code` `backup_busy`, starting the download again in a\nfew minutes may work.\\n\n`next_live_download_at` says when a new Live download can be started, or is null when it can start now.",
	Example:           "  hostinger horizons websites download 123e4567-e89b-12d3-a456-426614174000",
	ValidArgsFunction: cobra.NoFileCompletions,
	RunE: func(cmd *cobra.Command, args []string) error {
		args = utils.PromptedArgs(cmd, args)
		call := func(ctx context.Context) ([]byte, int, error) {
			r, err := api.Request().HorizonsGetWebsiteDownloadV1WithResponse(ctx, args[0])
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
	utils.RegisterArgs(DownloadCmd, utils.StringArg("website-id"))
}
