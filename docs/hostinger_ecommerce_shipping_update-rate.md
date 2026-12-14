## hostinger ecommerce shipping update-rate

Update a shipping rate

### Synopsis

Change a rate of a shipping zone. Omitted fields keep their value. The subtotal and weight
conditions are replaced as a whole when any of them is sent: send every condition the rate should
keep, because an omitted one is removed and the rate is then offered to more carts. Amounts are in
the smallest currency unit, weights in grams. 400 codes: shipping_rate_provider_unavailable,
shipping_rate_name_required (moving a carrier rate to `manual` without a name). 404:
shipping_zone_not_found, shipping_rate_not_found. 409: shipping_rate_provider_managed (the rate
belongs to a provider changed only in the store admin). Errors return the upstream code in
`message`, as `[Ecommerce:<code>] <reason>`.

```
hostinger ecommerce shipping update-rate <store_id> <zone_id> <rate_id> [flags]
```

### Examples

```
  hostinger ecommerce shipping update-rate store_01J8Z5F8W9K8M4A7B3C2D1E0FG reg_01K4A6J01SV40DT2NJM1H4CEV8 so_01K4A6J01SV40DT2NJM1H4CEV8
```

### Options

```
      --amount int                 New price in the smallest unit of the zone currency. 0 is free shipping.
  -h, --help[=true|false]          help for update-rate
      --max-subtotal int           Offer the rate below this cart subtotal (exclusive), in the smallest currency unit. 0 or null: no maximum.
      --max-weight int             Offer the rate below this total cart weight in grams (exclusive). 0 or null: no maximum.
      --min-subtotal int           Offer the rate from this cart subtotal (inclusive), in the smallest currency unit. 0 or null: no minimum. Use subtotal or weight conditions, not both.
      --min-weight int             Offer the rate from this total cart weight in grams (inclusive). 0 or null: no minimum.
      --name manual                Omit to keep the name. Required when moving a carrier rate to manual.
      --preselected[=true|false]   Select this rate by default at checkout. Clears the default from other rates of the zone whose subtotal range overlaps.
      --provider-id manual         Omit to keep the rate's provider. manual for the store's own rate, or a carrier `id` from the shipping providers list.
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

