## hostinger ecommerce shipping delete-zone

Delete a shipping zone

### Synopsis

Delete a shipping zone together with all of its rates; they cannot be restored. Shoppers in its
countries can no longer check out unless another zone covers them. Placed orders keep their
shipping. The store's last zone cannot be deleted (409 shipping_zone_last). Deleting an already
deleted zone succeeds. To stop shipping to only some countries, update the zone instead. Errors
return the upstream code in `message`, as `[Ecommerce:<code>] <reason>`.

```
hostinger ecommerce shipping delete-zone <store_id> <zone_id> [flags]
```

### Examples

```
  hostinger ecommerce shipping delete-zone store_01J8Z5F8W9K8M4A7B3C2D1E0FG reg_01K4A6J01SV40DT2NJM1H4CEV8
```

### Options

```
  -h, --help[=true|false]   help for delete-zone
  -y, --yes[=true|false]    Skip the confirmation prompt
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

