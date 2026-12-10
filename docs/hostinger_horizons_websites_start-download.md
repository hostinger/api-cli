## hostinger horizons websites start-download

Start website download

### Synopsis

Start preparing a download of a Hostinger AI Builder website's project: its source code, its `.env` secrets
and its database data, in one `.tar.gz` archive.\n
Use this tool when the user asks to download or export their website's code or project, or to run it locally.\n
Set `version` to `live` for the published website, or to `test` for the preview in Hostinger AI Builder.
Downloading `test` stops the preview for a few minutes while it is backed up: tell the user.
To download one of the website's daily backups instead, set `version` to `live` and `backup_id` to an `id`
from the `List website backups` tool.\n
Before starting one, check the `Get website download` tool: a `ready` download of the same version and backup
whose `expires_at` has not passed can be given to the user instead.\n
This tool returns right away with `status` `preparing`. Poll the `Get website download` tool every 30 seconds
or so until `status` is `ready` or `failed`.\n
Only the website owner can download it. When the download cannot start, the error message carries a code, as
in `[Horizons:backup_busy] ...`: `action_in_progress` means another download, build or publish of the website
is running, so retry once it ends; `backup_busy` means retry in a few minutes; `live_download_unavailable`
means the website was never published or uses Supabase, so it has no Live download;
`project_download_snapshot_not_found` means the backup no longer exists, so list the backups again;
`project_download_rate_limited` means a Live download of the website became ready in the last hour:
`next_live_download_at` from the `Get website download` tool says when the next one can start, and daily
backups can still be downloaded.

```
hostinger horizons websites start-download <website-id> [flags]
```

### Examples

```
  hostinger horizons websites start-download 123e4567-e89b-12d3-a456-426614174000 --version live
```

### Options

```
      --backup-id id        Download this Live daily backup instead of the website as it is now: an id from the `List website backups` tool. Only with `version` `live`.
  -h, --help[=true|false]   help for start-download
      --version live        Which version of the website to download: live for the published website, `test` for the preview in Hostinger AI Builder. Downloading `test` stops the preview while it is backed up. (one of: test, live)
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

* [hostinger horizons websites](hostinger_horizons_websites.md)	 - Websites commands

