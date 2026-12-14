## hostinger ecommerce shipping delete-rate

Delete a shipping rate

### Synopsis

Remove a rate from a shipping zone so shoppers can no longer pick it at checkout; placed orders keep
their shipping. The removal is permanent. A zone must keep at least one rate: removing its last rate
returns 409 shipping_rate_last, so create the replacement rate first. 409
shipping_rate_provider_managed: the rate belongs to a provider changed only in the store admin.
Errors return the upstream code in `message`, as `[Ecommerce:<code>] <reason>`.

```
hostinger ecommerce shipping delete-rate <store_id> <zone_id> <rate_id> [flags]
```

### Examples

```
  hostinger ecommerce shipping delete-rate store_01J8Z5F8W9K8M4A7B3C2D1E0FG reg_01K4A6J01SV40DT2NJM1H4CEV8 so_01K4A6J01SV40DT2NJM1H4CEV8
```

### Options

```
  -h, --help[=true|false]   help for delete-rate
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

