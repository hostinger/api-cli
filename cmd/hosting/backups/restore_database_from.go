package backups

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

var RestoreDatabaseFromCmd = &cobra.Command{
	Use:     "restore-database-from [username]",
	Short:   "Restore database from backup",
	Long:    "Restores one database of the hosting account from a `databases` backup snapshot,\nreplacing its current content. Everything written to the database since the snapshot\n(new posts, orders, users, settings) is lost. Confirm with the user before calling it:\ntell them which database will be restored and from which snapshot date.\n\nIt restores no files, so website files (themes, plugins, uploads, wp-config.php) stay as\nthey are now. For a full website restore, also call `Restore files from backup`.\n\nTake `archive_id` and `snapshot_id` of a `databases` snapshot from `List backup snapshots`\n(`types=databases`); `database_name` is that snapshot's `name` up to its first dot, e.g.\n`u123456789_wordpress`. A database that no longer exists is recreated only while the\naccount is below its plan's database limit.\n\nThe restore runs in the background: the response returns right away with the restore\n`id`. Poll `List account backup restores` every minute or so and find the restore by that\n`id` until its status is `completed` or `failed` (with the reason in `error`). Do not\nstart the restore again while it is `processing`.\n\nOnly one restore of an account can run at a time: while any restore is `processing` the\nendpoint returns 409. Returns 404 when the snapshot is not a `databases` snapshot of the\naccount, and 422 when `database_name` does not match the snapshot, when the database\nlimit is reached, for demo accounts and for accounts being transferred or removed. Files\nand database restores share one limit of 10 calls per minute (429 above that).\nProvide the hosting account username in the path; it can be obtained from\nGET /api/hosting/v1/websites (the `username` field).\n\nThe hosting account can be given as [username] or left out, in which case it comes from --username, HOSTINGER_USERNAME, the website named by --domain or HOSTINGER_DOMAIN, the .hostinger/site.json written by `hostinger up` or `hostinger link`, default_domain in the config file, or a prompt when run in a terminal.",
	Example: "  hostinger hosting backups restore-database-from u123456789 --archive-id 579873acaba1f4ee1dcbaa8688e15465 --database-name u123456789_wordpress --snapshot-id e0ac1aaa",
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
		typed := len(args) > 0
		username, args, err := site.ResolveUsername(cmd, args, 0)
		if err != nil {
			return api.CommandError(err)
		}
		body, err := restoreDatabaseFromBody(cmd)
		if err != nil {
			return err
		}
		payload, err := json.Marshal(body)
		if err != nil {
			return err
		}
		// Last step before the request: every input check has passed. Name
		// the target, which may have come from the link.
		if err := utils.ConfirmScoped(cmd, "Restore database from backup", append([]string{username}, args...), typed); err != nil {
			return err
		}
		call := func(ctx context.Context) ([]byte, int, error) {
			r, err := api.Request().HostingRestoreDatabaseFromBackupV1WithBodyWithResponse(ctx, username, "application/json", bytes.NewReader(payload))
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
	utils.RegisterScopedArgs(RestoreDatabaseFromCmd, 1, utils.StringArg("username"))
	RestoreDatabaseFromCmd.Flags().StringP("archive-id", "", "", "`archive_id` of a `databases` snapshot, as returned by `List backup snapshots`")
	RestoreDatabaseFromCmd.Flags().StringP("database-name", "", "", "Database stored in the snapshot: the snapshot `name` up to its first dot, e.g. `u123456789_wordpress` for `u123456789_wordpress.20261104194506.sql.gz`")
	RestoreDatabaseFromCmd.Flags().StringP("snapshot-id", "", "", "`snapshot_id` of the same `databases` snapshot, as returned by `List backup snapshots`")
	RestoreDatabaseFromCmd.MarkFlagRequired("archive-id")
	RestoreDatabaseFromCmd.MarkFlagRequired("database-name")
	RestoreDatabaseFromCmd.MarkFlagRequired("snapshot-id")
	RestoreDatabaseFromCmd.RegisterFlagCompletionFunc("archive-id", cobra.NoFileCompletions)
	RestoreDatabaseFromCmd.RegisterFlagCompletionFunc("database-name", cobra.NoFileCompletions)
	RestoreDatabaseFromCmd.RegisterFlagCompletionFunc("snapshot-id", cobra.NoFileCompletions)
	RestoreDatabaseFromCmd.Flags().BoolP("yes", "y", false, "Skip the confirmation prompt")
}

func restoreDatabaseFromBody(cmd *cobra.Command) (map[string]any, error) {
	body := map[string]any{}
	archiveIdVal, _ := cmd.Flags().GetString("archive-id")
	body["archive_id"] = archiveIdVal
	databaseNameVal, _ := cmd.Flags().GetString("database-name")
	body["database_name"] = databaseNameVal
	snapshotIdVal, _ := cmd.Flags().GetString("snapshot-id")
	body["snapshot_id"] = snapshotIdVal
	return body, nil
}
