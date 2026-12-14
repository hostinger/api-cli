## hostinger ecommerce taxes set-tax-region-rate

Set a tax region rate

### Synopsis

Set the rate shoppers from a tax region pay. A region has one rate: this creates it when the region
has none and otherwise replaces its code and rate. Open checkouts pick up the new rate when their
items, address, discounts or shipping change; placed orders keep their tax. To stop charging tax in
a region, delete it. 409 tax_region_has_multiple_tax_rates: the region already has more than one
rate; delete and recreate it. Errors return the upstream code in `message`, as `[Ecommerce:<code>]
<reason>`.

```
hostinger ecommerce taxes set-tax-region-rate <store_id> <tax_region_id> [flags]
```

### Examples

```
  hostinger ecommerce taxes set-tax-region-rate store_01J8Z5F8W9K8M4A7B3C2D1E0FG txreg_01K4A6J01SV40DT2NJM1H4CEV8 --code VAT --rate 21
```

### Options

```
      --code string                           The tax name shown to shoppers, such as VAT or GST.
  -h, --help[=true|false]                     help for set-tax-region-rate
      --is-applied-to-shipping[=true|false]   Whether the rate is also charged on shipping. Omit to keep the current value (false for a new rate).
      --rate float                            The rate as a percentage with at most 3 decimal places; 21 means 21%.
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

