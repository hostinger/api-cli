## hostinger domains portfolio renewal-information

Get domain renewal information

### Synopsis

Retrieve renewal information for a specified domain, including its status, current
expiration date, whether it can be renewed, whether it is in its grace or redemption period,
and when each of those periods ends.

Only domains registered at Hostinger have renewal information. A domain registered elsewhere,
even one used by a Hostinger website or DNS zone, returns 404 `Domain is not registered at
Hostinger`. Call `Get domain list` first to see which domains are in the portfolio.

Use this endpoint to build renewal automation and expiry monitoring for a single domain.

The domain can be given as [domain] or left out, in which case it comes from --domain, HOSTINGER_DOMAIN, the .hostinger/site.json written by `hostinger up` or `hostinger link` when that website's domain belongs to the account, default_domain in the config file, or a prompt when run in a terminal.

```
hostinger domains portfolio renewal-information [domain] [flags]
```

### Examples

```
  hostinger domains portfolio renewal-information mydomain.tld
```

### Options

```
  -h, --help[=true|false]   help for renewal-information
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

