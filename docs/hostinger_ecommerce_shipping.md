## hostinger ecommerce shipping

Shipping commands

```
hostinger ecommerce shipping [flags]
```

### Options

```
  -h, --help[=true|false]   help for shipping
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

* [hostinger ecommerce](hostinger_ecommerce.md)	 - Ecommerce commands
* [hostinger ecommerce shipping create-rate](hostinger_ecommerce_shipping_create-rate.md)	 - Create a shipping rate
* [hostinger ecommerce shipping create-zone](hostinger_ecommerce_shipping_create-zone.md)	 - Create a shipping zone
* [hostinger ecommerce shipping delete-rate](hostinger_ecommerce_shipping_delete-rate.md)	 - Delete a shipping rate
* [hostinger ecommerce shipping delete-zone](hostinger_ecommerce_shipping_delete-zone.md)	 - Delete a shipping zone
* [hostinger ecommerce shipping list-providers](hostinger_ecommerce_shipping_list-providers.md)	 - List shipping providers
* [hostinger ecommerce shipping list-zones](hostinger_ecommerce_shipping_list-zones.md)	 - List shipping zones
* [hostinger ecommerce shipping set-store](hostinger_ecommerce_shipping_set-store.md)	 - Set store shipping
* [hostinger ecommerce shipping update-rate](hostinger_ecommerce_shipping_update-rate.md)	 - Update a shipping rate
* [hostinger ecommerce shipping update-zone](hostinger_ecommerce_shipping_update-zone.md)	 - Update a shipping zone

