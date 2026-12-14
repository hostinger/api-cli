## hostinger ecommerce products preview-type-change

Preview product type change

### Synopsis

Show, without changing anything, what changing products between physical, service and digital would
do: which are blocked and why, which become Inactive, which sales channels they leave and which data
stays stored but unused. Call it before changing the type. Booking, subscription, print on demand,
gift card and donation products are not supported. 402 product_type_not_allowed: the store's plan
does not allow the type. Errors return the upstream code in `message`, as `[Ecommerce:<code>]
<reason>`.

```
hostinger ecommerce products preview-type-change <store_id> [flags]
```

### Examples

```
  hostinger ecommerce products preview-type-change store_01J8Z5F8W9K8M4A7B3C2D1E0FG --product-ids value --type digital
```

### Options

```
  -h, --help[=true|false]     help for preview-type-change
      --product-ids strings   The products to change, up to 10000.
      --type string           The type to change the products to. (one of: physical, service, digital)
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

* [hostinger ecommerce products](hostinger_ecommerce_products.md)	 - Products commands

