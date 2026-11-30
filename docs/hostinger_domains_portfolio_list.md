## hostinger domains portfolio list

Get domain list

### Synopsis

Retrieve all domains associated with your account.

A plan can include both a free domain (`type: free_domain`) and a free domain
transfer (`type: free_domain_transfer`). They are alternatives: claiming one
removes the other, which may still be listed for a short time after the claim.

A domain held for verification before it is registered has `status: pending_verification`,
and its `verification` field says what registration waits for: a manual review, an SMS code,
or owner contact verification.

Each domain's `folders` lists the domain folders (#tag/domains-folders) it is in. It is empty for
items whose `type` is not `domain`.

Use this endpoint to view user's domain portfolio.

```
hostinger domains portfolio list [flags]
```

### Examples

```
  hostinger domains portfolio list
```

### Options

```
  -h, --help[=true|false]   help for list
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

