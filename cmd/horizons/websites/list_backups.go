package websites

import (
	"context"

	"github.com/hostinger/api-cli/api"
	"github.com/hostinger/api-cli/output"
	"github.com/hostinger/api-cli/utils"
	"github.com/spf13/cobra"
)

var ListBackupsCmd = &cobra.Command{
	Use:               "list-backups <website-id>",
	Short:             "List website backups",
	Long:              "List the daily backups of a published Hostinger AI Builder website, newest first.\\n\nUse this tool when the user asks to download an earlier version of their website's project, such as\nyesterday's. Pass the chosen backup's `id` as `backup_id`, with `version` `live`, to the\n`Start website download` tool.\\n\nOnly the website owner can list them. An error message carries a code, as in `[Horizons:backup_busy] ...`:\n`live_download_unavailable` means the website was never published or uses Supabase, so it has no backups to\ndownload; `backup_busy` means retry in a few minutes.",
	Example:           "  hostinger horizons websites list-backups 123e4567-e89b-12d3-a456-426614174000",
	ValidArgsFunction: cobra.NoFileCompletions,
	RunE: func(cmd *cobra.Command, args []string) error {
		args = utils.PromptedArgs(cmd, args)
		call := func(ctx context.Context) ([]byte, int, error) {
			r, err := api.Request().HorizonsListWebsiteBackupsV1WithResponse(ctx, args[0])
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
	utils.RegisterArgs(ListBackupsCmd, utils.StringArg("website-id"))
}
