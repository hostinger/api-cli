## hostinger horizons websites list-backups

List website backups

### Synopsis

List the daily backups of a published Hostinger AI Builder website, newest first.\n
Use this tool when the user asks to download an earlier version of their website's project, such as
yesterday's. Pass the chosen backup's `id` as `backup_id`, with `version` `live`, to the
`Start website download` tool.\n
Only the website owner can list them. An error message carries a code, as in `[Horizons:backup_busy] ...`:
`live_download_unavailable` means the website was never published or uses Supabase, so it has no backups to
download; `backup_busy` means retry in a few minutes.

```
hostinger horizons websites list-backups <website-id> [flags]
```

### Examples

```
  hostinger horizons websites list-backups 123e4567-e89b-12d3-a456-426614174000
```

### Options

```
  -h, --help[=true|false]   help for list-backups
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

