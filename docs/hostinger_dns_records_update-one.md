## hostinger dns records update-one

Update one DNS record

### Synopsis

Replace the value of exactly one DNS record of the selected domain.

The record is found by `name`, `type` and its current value in `content`, and its value is replaced
with `new_content`. Every other value with the same name and type is kept. If no record matches,
nothing changes and the response is `404`. `content` is matched the way the zone records list shows
it; a trailing dot on `CNAME`, `MX`, `NS` and `SRV` targets and quotes around `TXT` values are optional,
and names and targets are compared in any letter case (`TXT` text is compared exactly).

If any value with this name and type is disabled, the response is `409` and nothing changes, because
writing the set back would enable it. Change such records with the update DNS records endpoint.

The record set is read and then written back, which is not atomic: a change made to the same
name and type in between is overwritten. Do not change the same name and type in parallel.

To add a value, use the add DNS record endpoint. To remove one, use the delete DNS records endpoint
with `content`.

Use this endpoint to change one record, such as an `A` record's IP address or one `TXT` value.

The domain can be given as [domain] or left out, in which case it comes from --domain, HOSTINGER_DOMAIN, the .hostinger/site.json written by `hostinger up` or `hostinger link` when that website's domain belongs to the account, default_domain in the config file, or a prompt when run in a terminal.

```
hostinger dns records update-one [domain] [flags]
```

### Examples

```
  hostinger dns records update-one mydomain.tld --content google-site-verification=abc123 --name @ --new-content google-site-verification=def456 --type TXT
```

### Options

```
      --content string        Current value of the one record to change, as returned by the zone records list
  -h, --help[=true|false]     help for update-one
      --name @                Name of the record: @ for the domain itself, or a subdomain such as `www`
      --new-content content   Value that replaces content
      --ttl int               TTL (Time-To-Live) in seconds for every value of this name and type. Kept when omitted
      --type string           Type of the record (one of: A, AAAA, CNAME, ALIAS, MX, TXT, NS, SOA, SRV, CAA)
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

* [hostinger dns records](hostinger_dns_records.md)	 - Zone commands

