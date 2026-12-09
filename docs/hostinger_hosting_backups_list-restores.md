## hostinger hosting backups list-restores

List account backup restores

### Synopsis

Returns the 10 most recent backup restores of the hosting account, newest first, in any
status. Use it to check whether a restore is still `processing`, has `completed`, or has
`failed`; a failed restore gives the reason in `error` and `error_code` when one was
recorded. A restore of the account is running when any listed restore is `processing`.

Each restore says what it restored: `domain` for a website, `paths` for files and
`database_name` for a database. Website and WordPress restores list their files and
database steps under `children`, each with its own status.

Use `types` to list only restores of some types, e.g. `types=files,databases`.

The hosting account can be given as [username] or left out, in which case it comes from --username, HOSTINGER_USERNAME, the website named by --domain or HOSTINGER_DOMAIN, the .hostinger/site.json written by `hostinger up` or `hostinger link`, default_domain in the config file, or a prompt when run in a terminal.

```
hostinger hosting backups list-restores [username] [flags]
```

### Examples

```
  hostinger hosting backups list-restores u123456789
```

### Options

```
  -h, --help[=true|false]   help for list-restores
      --types strings       Filter by restore type, e.g. files,databases. Accepts a comma-separated list. When omitted, restores of every type are listed. (one of: files, databases, websites, wordpress)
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

