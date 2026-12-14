## hostinger ecommerce taxes list-tax-region-countries

List tax region countries

### Synopsis

List the countries a tax region can contain, each with the province codes to send for it. For a
country with a non-empty `provinces` list send the province codes the region covers; otherwise send
`provinces: []`. The list does not exclude countries another region already covers.

```
hostinger ecommerce taxes list-tax-region-countries <store_id> [flags]
```

### Examples

```
  hostinger ecommerce taxes list-tax-region-countries store_01J8Z5F8W9K8M4A7B3C2D1E0FG
```

### Options

```
  -h, --help[=true|false]   help for list-tax-region-countries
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

* [hostinger ecommerce taxes](hostinger_ecommerce_taxes.md)	 - Taxes commands

