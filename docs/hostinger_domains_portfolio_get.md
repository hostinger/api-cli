## hostinger domains portfolio get

Get domain details

### Synopsis

Retrieve detailed information for specified domain.

A domain is found here only once it is registered. Until then, `Get domain list` shows it, and
its `verification` field says what registration waits for when the domain is held for
verification.

After registration, the registry may require the owner contact to be verified by email, phone
number or contact name before a deadline, after which the domain is suspended. The
`contact_verification` field shows what needs verifying, its state and the deadline.

Only domains registered at Hostinger are found here. A domain registered elsewhere, even one used
by a Hostinger website or DNS zone, returns 404 `Domain is not registered at Hostinger`. Call
`Get domain list` first to see which domains are in the portfolio.

Use this endpoint to view comprehensive domain configuration and status.

The domain can be given as [domain] or left out, in which case it comes from --domain, HOSTINGER_DOMAIN, the .hostinger/site.json written by `hostinger up` or `hostinger link` when that website's domain belongs to the account, default_domain in the config file, or a prompt when run in a terminal.

```
hostinger domains portfolio get [domain] [flags]
```

### Examples

```
  hostinger domains portfolio get mydomain.tld
```

### Options

```
  -h, --help[=true|false]   help for get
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

* [hostinger domains portfolio](hostinger_domains_portfolio.md)	 - Portfolio commands

