## hostinger hosting websites list

List websites

### Synopsis

Retrieve a paginated list of websites (CloudLinux, Builder, and Horizons) accessible to the
authenticated client.

This endpoint returns websites from your hosting accounts as well as
websites from other client hosting accounts that have shared access
with you.

Each website includes a `website_type` field describing the type of
website detected on the underlying platform (`wordpress`, `builder`,
`horizons`, `nodejs`, or `other`). Some fields, such as
`vhost_type` and `root_directory`, only apply to
CloudLinux websites and are null for other platforms. `username` is null
only for a website that is not on a hosting account.

Use `website_types` to list only websites of a given detected type, e.g. only
WordPress websites (`website_types=wordpress`) or only Node.js websites
(`website_types=nodejs`). Combine with the other available query parameters to
filter by username, order ID, enabled status, or domain name for more targeted
results.

A website appears in this list before its server-side setup has finished, and
`is_enabled` reflects suspension, not readiness. To know when a newly created website
is ready for file, deploy or database operations, poll the list website setups
endpoint instead.

```
hostinger hosting websites list [flags]
```

### Examples

```
  hostinger hosting websites list
```

### Options

```
      --all[=true|false]          Fetch every page and print all items
      --domain string             Filter by domain name (case-insensitive substring match)
  -h, --help[=true|false]         help for list
      --is-enabled[=true|false]   Filter by enabled status
      --order-id int              Order ID
      --page int                  Page number
      --per-page int              Number of items per page (default 25)
      --username string           Filter by hosting account username
      --website-types strings     Filter by detected website type, e.g. wordpress,nodejs. Accepts a comma-separated list. (one of: wordpress, builder, horizons, nodejs, other)
```

### Options inherited from parent commands

```
      --config string           Config file (default is $HOME/.hostinger.yaml)
      --dry-run[=true|false]    Print the request as a curl command instead of sending it
  -o, --format string           Output format: table|json|yaml|tree (default: table on a terminal, json when piped)
      --jq string               Filter the JSON response with a jq expression, e.g. '.data[].id'
      --no-input[=true|false]   Never prompt; fail when an argument, flag or confirmation is missing
      --verbose[=true|false]    Print the config file used and each HTTP request to stderr
```

### SEE ALSO

* [hostinger hosting websites](hostinger_hosting_websites.md)	 - Websites commands

