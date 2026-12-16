## hostinger dns records add

Add DNS record

### Synopsis

Add one DNS record to the selected domain.

This endpoint only adds. Other values with the same name and type (for example SPF and verification
`TXT` records at `@`) are kept. `name` may be `@`, a subdomain such as `www`, or the full name
(`www.example.com`), in any letter case.

All values with the same name and type share one TTL: `ttl`, when given, changes it for all of them;
when omitted, the existing TTL is kept (a new name and type gets the default TTL for its type).

Adding a mail record (`MX`, or an SPF or DKIM `TXT`) to a domain without real mail records also removes
the placeholder anti-spoofing records Hostinger adds to such domains (a null `MX` and a reject-all SPF
and DMARC), because they would block the new mail setup.

The domain must have a DNS zone at Hostinger. If it has none, for example because its DNS is hosted
by another provider, the response is `404` and nothing changes.

To change one existing value, use the update one DNS record endpoint. To remove one, use the
delete DNS records endpoint with `content`.

Use this endpoint to add a record such as a verification `TXT`, an `MX` or a subdomain `A` record.

The domain can be given as [domain] or left out, in which case it comes from --domain, HOSTINGER_DOMAIN, the .hostinger/site.json written by `hostinger up` or `hostinger link` when that website's domain belongs to the account, default_domain in the config file, or a prompt when run in a terminal.

```
hostinger dns records add [domain] [flags]
```

### Examples

```
  hostinger dns records add mydomain.tld --content google-site-verification=abc123 --name @ --type TXT
```

### Options

```
      --content A           Value of the record to add, e.g. an IP address for A or the text for `TXT`
  -h, --help[=true|false]   help for add
      --name @              Name of the record: @ for the domain itself, or a subdomain such as `www`. The full name (`www.example.com`) also works
      --ttl int             TTL (Time-To-Live) in seconds for every value of this name and type. Kept when omitted
      --type string         Type of the record (one of: A, AAAA, CNAME, ALIAS, MX, TXT, NS, SOA, SRV, CAA)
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

