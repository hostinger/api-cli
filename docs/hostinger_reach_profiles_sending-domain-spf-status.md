## hostinger reach profiles sending-domain-spf-status

Get sending domain SPF status

### Synopsis

Look up the live SPF record of the profile's connected sending domain and explain what is
wrong with it.

Every `include` and `redirect` is followed. `is_valid` is `false` whenever `errors` is not
empty; each error and warning is a machine `code` (for example `spf.multiple_records`,
`spf.lookup_limit_exceeded`, `spf.include_no_record`) with the `params` needed to explain it,
such as the offending domain. `total_lookups` counts the DNS lookups the record needs against
the SPF limit in `lookup_limit`, and `tree` is the expanded record, for pointing at the include
that causes a problem.

Use it when the DNS status endpoint reports SPF as not valid, to explain why. The fix itself
is the suggested SPF value from the DNS status, which replaces the current record. Returns
`422` (`DOMAIN_NOT_FOUND`) when no domain is connected. Read-only: it changes no DNS record
and does not check MX, DKIM or DMARC.

```
hostinger reach profiles sending-domain-spf-status <profile-uuid> [flags]
```

### Examples

```
  hostinger reach profiles sending-domain-spf-status 550e8400-e09b-41d4-a716-400055000000
```

### Options

```
  -h, --help[=true|false]   help for sending-domain-spf-status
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

* [hostinger reach profiles](hostinger_reach_profiles.md)	 - Profiles commands

