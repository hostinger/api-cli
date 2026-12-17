## hostinger hosting backups list-snapshots

List backup snapshots

### Synopsis

Returns the snapshots of the hosting account's backups from the last 49 days, newest first.
A backup is taken of the whole account at a point in time; each snapshot of it holds the
files of the account or one database. Use it to tell which backups exist, of which type and
from when.

Use `types` to list only snapshots of some types, e.g. `types=files,databases`. The list
holds no download links.

To restore from a snapshot, pass its `archive_id` and `snapshot_id` to `Restore files from
backup` or `Restore database from backup`.

The hosting account can be given as [username] or left out, in which case it comes from --username, HOSTINGER_USERNAME, the website named by --domain or HOSTINGER_DOMAIN, the .hostinger/site.json written by `hostinger up` or `hostinger link`, default_domain in the config file, or a prompt when run in a terminal.

```
hostinger hosting backups list-snapshots [username] [flags]
```

### Examples

```
  hostinger hosting backups list-snapshots u123456789
```

### Options

```
  -h, --help[=true|false]   help for list-snapshots
      --types strings       Filter by snapshot type, e.g. files,databases. Accepts a comma-separated list. When omitted, snapshots of every type are listed. (one of: files, databases)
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

