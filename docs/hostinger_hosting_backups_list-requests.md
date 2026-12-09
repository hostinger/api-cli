## hostinger hosting backups list-requests

List account backup requests

### Synopsis

Returns the recent backup requests of the hosting account, newest first. Use it to follow a
backup requested with POST /api/hosting/v1/accounts/{username}/backups: find the request by
its `id`. It stays `pending` while the backup is created, then becomes `completed` with the
`archive_id` of the new backup, or `failed` with the reason in `error`.

Backups requested through this API have the type `create`. The list can also contain
`download_prepare` requests, which follow a backup being prepared for download in hPanel.

Requests are listed for a few hours only; a request that no longer appears is not running.

The hosting account can be given as [username] or left out, in which case it comes from --username, HOSTINGER_USERNAME, the website named by --domain or HOSTINGER_DOMAIN, the .hostinger/site.json written by `hostinger up` or `hostinger link`, default_domain in the config file, or a prompt when run in a terminal.

```
hostinger hosting backups list-requests [username] [flags]
```

### Examples

```
  hostinger hosting backups list-requests u123456789
```

### Options

```
  -h, --help[=true|false]   help for list-requests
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

