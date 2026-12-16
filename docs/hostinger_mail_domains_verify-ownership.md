## hostinger mail domains verify-ownership

Verify mail domain ownership

### Synopsis

Check whether you own a domain before attaching it to a mail order, and get the
DNS records that prove ownership when you do not own it yet.

A domain registered in your Hostinger account, or one whose ownership was proven
before, returns `is_verified: true` and needs nothing else. For any other domain
the response has `is_verified: false` together with a TXT record and a list of
nameservers: add the TXT record to the domain's DNS zone, or point the domain to
the nameservers, then call this endpoint again. Each call re-checks the domain.
DNS changes take time to propagate, so wait about a minute between calls.

Once the domain is verified, attach it to the order with the set up order domain
endpoint (`POST /api/mail/v1/orders/{orderId}/setup`).

```
hostinger mail domains verify-ownership [flags]
```

### Examples

```
  hostinger mail domains verify-ownership --domain example.com
```

### Options

```
      --domain string       Domain to verify ownership of. A subdomain is resolved to its registrable domain.
  -h, --help[=true|false]   help for verify-ownership
```

### Options inherited from parent commands

```
      --config string           Config file (default is $HOME/.hostinger.yaml)
      --dry-run[=true|false]    Print the request as a curl command instead of sending it
  -o, --format string           Output format: table|json|yaml|tree (default: table on a terminal, json when piped)
      --jq string               Filter the JSON response with a jq expression, e.g. '.data[].id'
      --no-input[=true|false]   Never prompt; fail when an argument, flag or confirmation is missing
      --order-id string         Order for commands that act on an order (default: HOSTINGER_ORDER_ID, .hostinger/site.json for hosting, or a prompt)
      --username string         Hosting account for commands that act on an account (default: HOSTINGER_USERNAME, the website from --domain, or .hostinger/site.json)
      --verbose[=true|false]    Print the config file used and each HTTP request to stderr
```

### SEE ALSO

* [hostinger mail domains](hostinger_mail_domains.md)	 - Domains commands

