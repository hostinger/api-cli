## hostinger horizons websites download

Get website download

### Synopsis

Get the latest project download of a Hostinger AI Builder website started in the last 7 days, whether with the
`Start website download` tool or from the Hostinger AI Builder editor. `download` is null when there is none.
Check its `version` and `backup_id` before giving its link to the user.\n
Poll it every 30 seconds or so while `status` is `preparing`.
When `status` is `ready`, give the user the `url` and tell them it needs no login, holds the website's code,
secrets and data, and stops working at `expires_at`. Never post the link anywhere public or share it with
anyone but the user. A coding agent may also download the archive itself to run the project locally.
When `status` is `failed`, tell the user; with `error_code` `backup_busy`, starting the download again in a
few minutes may work.\n
`next_live_download_at` says when a new Live download can be started, or is null when it can start now.

```
hostinger horizons websites download <website-id> [flags]
```

### Examples

```
  hostinger horizons websites download 123e4567-e89b-12d3-a456-426614174000
```

### Options

```
  -h, --help[=true|false]   help for download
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

