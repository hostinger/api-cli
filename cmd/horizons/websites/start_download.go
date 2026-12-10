package websites

import (
	"bytes"
	"context"
	"encoding/json"

	"github.com/hostinger/api-cli/api"
	"github.com/hostinger/api-cli/output"
	"github.com/hostinger/api-cli/utils"
	"github.com/spf13/cobra"
)

var StartDownloadCmd = &cobra.Command{
	Use:               "start-download <website-id>",
	Short:             "Start website download",
	Long:              "Start preparing a download of a Hostinger AI Builder website's project: its source code, its `.env` secrets\nand its database data, in one `.tar.gz` archive.\\n\nUse this tool when the user asks to download or export their website's code or project, or to run it locally.\\n\nSet `version` to `live` for the published website, or to `test` for the preview in Hostinger AI Builder.\nDownloading `test` stops the preview for a few minutes while it is backed up: tell the user.\nTo download one of the website's daily backups instead, set `version` to `live` and `backup_id` to an `id`\nfrom the `List website backups` tool.\\n\nBefore starting one, check the `Get website download` tool: a `ready` download of the same version and backup\nwhose `expires_at` has not passed can be given to the user instead.\\n\nThis tool returns right away with `status` `preparing`. Poll the `Get website download` tool every 30 seconds\nor so until `status` is `ready` or `failed`.\\n\nOnly the website owner can download it. When the download cannot start, the error message carries a code, as\nin `[Horizons:backup_busy] ...`: `action_in_progress` means another download, build or publish of the website\nis running, so retry once it ends; `backup_busy` means retry in a few minutes; `live_download_unavailable`\nmeans the website was never published or uses Supabase, so it has no Live download;\n`project_download_snapshot_not_found` means the backup no longer exists, so list the backups again;\n`project_download_rate_limited` means a Live download of the website became ready in the last hour:\n`next_live_download_at` from the `Get website download` tool says when the next one can start, and daily\nbackups can still be downloaded.",
	Example:           "  hostinger horizons websites start-download 123e4567-e89b-12d3-a456-426614174000 --version live",
	ValidArgsFunction: cobra.NoFileCompletions,
	RunE: func(cmd *cobra.Command, args []string) error {
		args = utils.PromptedArgs(cmd, args)
		if err := utils.EnumCheck(cmd, "version", []string{"test", "live"}); err != nil {
			return err
		}
		body, err := startDownloadBody(cmd)
		if err != nil {
			return err
		}
		payload, err := json.Marshal(body)
		if err != nil {
			return err
		}
		call := func(ctx context.Context) ([]byte, int, error) {
			r, err := api.Request().HorizonsStartWebsiteDownloadV1WithBodyWithResponse(ctx, args[0], "application/json", bytes.NewReader(payload))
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
	utils.RegisterArgs(StartDownloadCmd, utils.StringArg("website-id"))
	StartDownloadCmd.Flags().StringP("backup-id", "", "", "Download this Live daily backup instead of the website as it is now: an `id` from the `List website backups` tool. Only with `version` `live`.")
	StartDownloadCmd.Flags().StringP("version", "", "", "Which version of the website to download: `live` for the published website, `test` for the preview in Hostinger AI Builder. Downloading `test` stops the preview while it is backed up. (one of: test, live)")
	StartDownloadCmd.MarkFlagRequired("version")
	StartDownloadCmd.RegisterFlagCompletionFunc("backup-id", cobra.NoFileCompletions)
	StartDownloadCmd.RegisterFlagCompletionFunc("version", cobra.FixedCompletions([]cobra.Completion{"test", "live"}, cobra.ShellCompDirectiveNoFileComp))
}

func startDownloadBody(cmd *cobra.Command) (map[string]any, error) {
	body := map[string]any{}
	if cmd.Flags().Changed("backup-id") {
		v, _ := cmd.Flags().GetString("backup-id")
		body["backup_id"] = v
	}
	versionVal, _ := cmd.Flags().GetString("version")
	body["version"] = versionVal
	return body, nil
}
