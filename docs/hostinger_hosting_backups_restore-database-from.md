## hostinger hosting backups restore-database-from

Restore database from backup

### Synopsis

Restores one database of the hosting account from a `databases` backup snapshot,
replacing its current content. Everything written to the database since the snapshot
(new posts, orders, users, settings) is lost. Confirm with the user before calling it:
tell them which database will be restored and from which snapshot date.

It restores no files, so website files (themes, plugins, uploads, wp-config.php) stay as
they are now. For a full website restore, also call `Restore files from backup`.

Take `archive_id` and `snapshot_id` of a `databases` snapshot from `List backup snapshots`
(`types=databases`); `database_name` is that snapshot's `name` up to its first dot, e.g.
`u123456789_wordpress`. A database that no longer exists is recreated only while the
account is below its plan's database limit.

The restore runs in the background: the response returns right away with the restore
`id`. Poll `List account backup restores` every minute or so and find the restore by that
`id` until its status is `completed` or `failed` (with the reason in `error`). Do not
start the restore again while it is `processing`.

Only one restore of an account can run at a time: while any restore is `processing` the
endpoint returns 409. Returns 404 when the snapshot is not a `databases` snapshot of the
account, and 422 when `database_name` does not match the snapshot, when the database
limit is reached, for demo accounts and for accounts being transferred or removed. Files
and database restores share one limit of 10 calls per minute (429 above that).
Provide the hosting account username in the path; it can be obtained from
GET /api/hosting/v1/websites (the `username` field).

The hosting account can be given as [username] or left out, in which case it comes from --username, HOSTINGER_USERNAME, the website named by --domain or HOSTINGER_DOMAIN, the .hostinger/site.json written by `hostinger up` or `hostinger link`, default_domain in the config file, or a prompt when run in a terminal.

```
hostinger hosting backups restore-database-from [username] [flags]
```

### Examples

```
  hostinger hosting backups restore-database-from u123456789 --archive-id 579873acaba1f4ee1dcbaa8688e15465 --database-name u123456789_wordpress --snapshot-id e0ac1aaa
```

### Options

```
      --archive-id archive_id     archive_id of a `databases` snapshot, as returned by `List backup snapshots`
      --database-name name        Database stored in the snapshot: the snapshot name up to its first dot, e.g. `u123456789_wordpress` for `u123456789_wordpress.20261104194506.sql.gz`
  -h, --help[=true|false]         help for restore-database-from
      --snapshot-id snapshot_id   snapshot_id of the same `databases` snapshot, as returned by `List backup snapshots`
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

