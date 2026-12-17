## hostinger hosting backups restore-files-from

Restore files from backup

### Synopsis

Restores selected files and directories of the hosting account from a `files` backup
snapshot, overwriting their current content. Changes made to those files since the
snapshot are lost. Confirm with the user before calling it: tell them which paths will be
restored and from which snapshot date.

It restores no database, so database content (WordPress posts, orders, users, settings)
stays as it is now. For a full website restore, also call `Restore database from backup`.

Take `archive_id` and `snapshot_id` of a `files` snapshot from `List backup snapshots`
(`types=files`). Each path starts with the account username, e.g.
`u123456789/domains/example.com/public_html/`; directories end with `/`. The API cannot
list a snapshot's contents, so pass only paths that existed when the snapshot was taken: a
missing path fails the whole restore, and that shows only later as `failed` in
`List account backup restores`.

The restore runs in the background: the response returns right away with the restore
`id`. Poll `List account backup restores` every minute or so and find the restore by that
`id` until its status is `completed` or `failed` (with the reason in `error`). Do not
start the restore again while it is `processing`.

Only one restore of an account can run at a time: while any restore is `processing` the
endpoint returns 409. Returns 404 when the snapshot is not a `files` snapshot of the
account, and 422 for demo accounts and accounts being transferred or removed. Files and
database restores share one limit of 10 calls per minute (429 above that).
Provide the hosting account username in the path; it can be obtained from
GET /api/hosting/v1/websites (the `username` field).

The hosting account can be given as [username] or left out, in which case it comes from --username, HOSTINGER_USERNAME, the website named by --domain or HOSTINGER_DOMAIN, the .hostinger/site.json written by `hostinger up` or `hostinger link`, default_domain in the config file, or a prompt when run in a terminal.

```
hostinger hosting backups restore-files-from [username] [flags]
```

### Examples

```
  hostinger hosting backups restore-files-from u123456789 --archive-id 579873acaba1f4ee1dcbaa8688e15465 --paths value --snapshot-id e0ac1aaa
```

### Options

```
      --archive-id archive_id     archive_id of a `files` snapshot, as returned by `List backup snapshots`
  -h, --help[=true|false]         help for restore-files-from
      --paths /                   Files and directories to restore. Each path starts with the account username followed by /, directories end with `/`, and no path contains `..`.
      --snapshot-id snapshot_id   snapshot_id of the same `files` snapshot, as returned by `List backup snapshots`
  -y, --yes[=true|false]          Skip the confirmation prompt
```

### Options inherited from parent commands

```
      --config string           Config file (default is $HOME/.hostinger.yaml)
      --domain string           Website domain for commands that act on a website (default: HOSTINGER_DOMAIN, .hostinger/site.json, or default_domain in the config)
      --dry-run[=true|false]    Print the request as a curl command instead of sending it
  -o, --format string           Output format: table|json|yaml|tree (default: table on a terminal, json when piped)
      --jq string               Filter the JSON response with a jq expression, e.g. '.data[].id'
      --no-input[=true|false]   Never prompt; fail when an argument, flag or confirmation is missing
      --order-id string         Order for commands that act on an order (default: HOSTINGER_ORDER_ID, .hostinger/site.json for hosting, or a prompt)
      --username string         Hosting account for commands that act on an account (default: HOSTINGER_USERNAME, the website from --domain, or .hostinger/site.json)
      --verbose[=true|false]    Print the config file used and each HTTP request to stderr
```

### SEE ALSO

* [hostinger hosting backups](hostinger_hosting_backups.md)	 - Backups commands

