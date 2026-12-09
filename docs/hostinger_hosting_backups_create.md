## hostinger hosting backups create

Create account backup

### Synopsis

Requests a new backup of the whole hosting account: its files and databases. Use it to
take a fresh backup before changing a website, such as updating WordPress or its plugins.

The backup is created in the background: the response returns right away with the backup
request in `status: pending`. Poll
GET /api/hosting/v1/accounts/{username}/backups/requests every minute or so and find the
request by its `id`: it becomes `completed` with the `archive_id` of the new backup, or
`failed` with the reason in `error`. Requests are listed for a few hours only.

Only one backup of an account can be created at a time: while one is pending the endpoint
returns 409 with its `backup_request_id`; follow that request instead of retrying.

A backup cannot be requested within 24 hours of the previous manual backup, or within
1 hour of an automatic one: the endpoint then returns 429 with a `Retry-After` header
giving the seconds to wait. Do not retry before then.

Returns 422 when the hosting plan does not include manual backups: they come with Business
and higher plans, not with Starter, Premium or free trial plans.
Provide the hosting account username in the path; it can be obtained from
GET /api/hosting/v1/websites (the `username` field).

The hosting account can be given as [username] or left out, in which case it comes from --username, HOSTINGER_USERNAME, the website named by --domain or HOSTINGER_DOMAIN, the .hostinger/site.json written by `hostinger up` or `hostinger link`, default_domain in the config file, or a prompt when run in a terminal.

```
hostinger hosting backups create [username] [flags]
```

### Examples

```
  hostinger hosting backups create u123456789
```

### Options

```
  -h, --help[=true|false]   help for create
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

