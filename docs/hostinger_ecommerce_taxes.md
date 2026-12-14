## hostinger ecommerce taxes

Taxes commands

```
hostinger ecommerce taxes [flags]
```

### Options

```
  -h, --help[=true|false]   help for taxes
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
* [hostinger ecommerce taxes create-tax-region](hostinger_ecommerce_taxes_create-tax-region.md)	 - Create a tax region
* [hostinger ecommerce taxes delete-tax-region](hostinger_ecommerce_taxes_delete-tax-region.md)	 - Delete a tax region
* [hostinger ecommerce taxes list-tax-region-countries](hostinger_ecommerce_taxes_list-tax-region-countries.md)	 - List tax region countries
* [hostinger ecommerce taxes list-tax-regions](hostinger_ecommerce_taxes_list-tax-regions.md)	 - List tax regions
* [hostinger ecommerce taxes set-tax-region-rate](hostinger_ecommerce_taxes_set-tax-region-rate.md)	 - Set a tax region rate
* [hostinger ecommerce taxes update-tax-region](hostinger_ecommerce_taxes_update-tax-region.md)	 - Update a tax region

