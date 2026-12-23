## hostinger billing catalog list

Get catalog item list

### Synopsis

Retrieve catalog items available for order.

Prices in catalog items is displayed as cents (without floating point),
e.g: float `17.99` is displayed as integer `1799`. Prices exclude VAT: an order's `total` adds it.
`first_period_price` is the price of the first billing period, often discounted, and `price` is
what each renewal costs.

Use this endpoint to view available services and pricing before placing orders. Once the user has
chosen a plan and period, order it with that price's `id` as `item_id` in the
orders endpoints (#tag/billing-orders).

```
hostinger billing catalog list [flags]
```

### Examples

```
  hostinger billing catalog list
```

### Options

```
      --category string     Filter catalog items by category (one of: DOMAIN, VPS, EMAIL, HOSTING, MANAGED_APPS)
  -h, --help[=true|false]   help for list
      --name *              Filter catalog items by name. Use * for wildcard search, e.g. `.COM*` to find .com domain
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

* [hostinger billing catalog](hostinger_billing_catalog.md)	 - Catalog commands

