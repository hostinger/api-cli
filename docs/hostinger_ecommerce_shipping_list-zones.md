## hostinger ecommerce shipping list-zones

List shipping zones

### Synopsis

List the store's shipping zones, oldest first: the countries each ships to and its rates with price,
subtotal and weight conditions and default selection. Use it to see where the store ships and at
what cost, and to get zone and rate IDs. A rate with a non-null `managed_by` from a provider the
shipping providers list does not return is changed only in the store admin. Amounts are in the
smallest currency unit.

```
hostinger ecommerce shipping list-zones <store_id> [flags]
```

### Examples

```
  hostinger ecommerce shipping list-zones store_01J8Z5F8W9K8M4A7B3C2D1E0FG
```

### Options

```
      --all[=true|false]    Fetch every page and print all items
  -h, --help[=true|false]   help for list-zones
      --page int            Page number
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

* [hostinger ecommerce shipping](hostinger_ecommerce_shipping.md)	 - Shipping commands

