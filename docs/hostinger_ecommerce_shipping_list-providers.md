## hostinger ecommerce shipping list-providers

List shipping providers

### Synopsis

List who can deliver a shipping rate of this store: `manual` (the store's own rate) and the carriers
available for the store's country, e.g. Omniva or LP Express. Pass an `id` as `provider_id` when
creating or updating a shipping rate. Connecting a carrier account is done in the store admin.

```
hostinger ecommerce shipping list-providers <store_id> [flags]
```

### Examples

```
  hostinger ecommerce shipping list-providers store_01J8Z5F8W9K8M4A7B3C2D1E0FG
```

### Options

```
  -h, --help[=true|false]   help for list-providers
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

