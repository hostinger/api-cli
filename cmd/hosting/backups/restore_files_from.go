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

var RestoreFilesFromCmd = &cobra.Command{
	Use:     "restore-files-from [username]",
	Short:   "Restore files from backup",
	Long:    "Restores selected files and directories of the hosting account from a `files` backup\nsnapshot, overwriting their current content. Changes made to those files since the\nsnapshot are lost. Confirm with the user before calling it: tell them which paths will be\nrestored and from which snapshot date.\n\nIt restores no database, so database content (WordPress posts, orders, users, settings)\nstays as it is now. For a full website restore, also call `Restore database from backup`.\n\nTake `archive_id` and `snapshot_id` of a `files` snapshot from `List backup snapshots`\n(`types=files`). Each path starts with the account username, e.g.\n`u123456789/domains/example.com/public_html/`; directories end with `/`. The API cannot\nlist a snapshot's contents, so pass only paths that existed when the snapshot was taken: a\nmissing path fails the whole restore, and that shows only later as `failed` in\n`List account backup restores`.\n\nThe restore runs in the background: the response returns right away with the restore\n`id`. Poll `List account backup restores` every minute or so and find the restore by that\n`id` until its status is `completed` or `failed` (with the reason in `error`). Do not\nstart the restore again while it is `processing`.\n\nOnly one restore of an account can run at a time: while any restore is `processing` the\nendpoint returns 409. Returns 404 when the snapshot is not a `files` snapshot of the\naccount, and 422 for demo accounts and accounts being transferred or removed. Files and\ndatabase restores share one limit of 10 calls per minute (429 above that).\nProvide the hosting account username in the path; it can be obtained from\nGET /api/hosting/v1/websites (the `username` field).\n\nThe hosting account can be given as [username] or left out, in which case it comes from --username, HOSTINGER_USERNAME, the website named by --domain or HOSTINGER_DOMAIN, the .hostinger/site.json written by `hostinger up` or `hostinger link`, default_domain in the config file, or a prompt when run in a terminal.",
	Example: "  hostinger hosting backups restore-files-from u123456789 --archive-id 579873acaba1f4ee1dcbaa8688e15465 --paths value --snapshot-id e0ac1aaa",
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
		body, err := restoreFilesFromBody(cmd)
		if err != nil {
			return err
		}
		payload, err := json.Marshal(body)
		if err != nil {
			return err
		}
		// Last step before the request: every input check has passed. Name
		// the target, which may have come from the link.
		if err := utils.ConfirmScoped(cmd, "Restore files from backup", append([]string{username}, args...), typed); err != nil {
			return err
		}
		call := func(ctx context.Context) ([]byte, int, error) {
			r, err := api.Request().HostingRestoreFilesFromBackupV1WithBodyWithResponse(ctx, username, "application/json", bytes.NewReader(payload))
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
	utils.RegisterScopedArgs(RestoreFilesFromCmd, 1, utils.StringArg("username"))
	RestoreFilesFromCmd.Flags().StringP("archive-id", "", "", "`archive_id` of a `files` snapshot, as returned by `List backup snapshots`")
	RestoreFilesFromCmd.Flags().StringSliceP("paths", "", nil, "Files and directories to restore. Each path starts with the account username followed by `/`, directories end with `/`, and no path contains `..`.")
	RestoreFilesFromCmd.Flags().StringP("snapshot-id", "", "", "`snapshot_id` of the same `files` snapshot, as returned by `List backup snapshots`")
	RestoreFilesFromCmd.MarkFlagRequired("archive-id")
	RestoreFilesFromCmd.MarkFlagRequired("paths")
	RestoreFilesFromCmd.MarkFlagRequired("snapshot-id")
	RestoreFilesFromCmd.RegisterFlagCompletionFunc("archive-id", cobra.NoFileCompletions)
	RestoreFilesFromCmd.RegisterFlagCompletionFunc("paths", cobra.NoFileCompletions)
	RestoreFilesFromCmd.RegisterFlagCompletionFunc("snapshot-id", cobra.NoFileCompletions)
	RestoreFilesFromCmd.Flags().BoolP("yes", "y", false, "Skip the confirmation prompt")
}

func restoreFilesFromBody(cmd *cobra.Command) (map[string]any, error) {
	body := map[string]any{}
	archiveIdVal, _ := cmd.Flags().GetString("archive-id")
	body["archive_id"] = archiveIdVal
	pathsVal, _ := cmd.Flags().GetStringSlice("paths")
	body["paths"] = pathsVal
	snapshotIdVal, _ := cmd.Flags().GetString("snapshot-id")
	body["snapshot_id"] = snapshotIdVal
	return body, nil
}
