## hostinger ecommerce shipping update-zone

Update a shipping zone

### Synopsis

Rename a shipping zone, replace its countries, or both; its rates stay unchanged. `countries`
replaces the zone's whole list: a country or province left out stops shipping through this zone, and
shoppers there can no longer check out unless another zone covers it. Send the zone's current
countries with the change applied. A country or province another zone covers returns 409
shipping_zone_country_taken and nothing changes; remove it from that zone first. Errors return the
upstream code in `message`, as `[Ecommerce:<code>] <reason>`.

JSON flags take inline JSON, @file.json, or - to read stdin. Example values:

  --countries
    [
      {
        "country_code": "de",
        "provinces": [
          "ca-bc"
        ]
      }
    ]

```
hostinger ecommerce shipping update-zone <store_id> <zone_id> [flags]
```

### Examples

```
  hostinger ecommerce shipping update-zone store_01J8Z5F8W9K8M4A7B3C2D1E0FG reg_01K4A6J01SV40DT2NJM1H4CEV8
```

### Options

```
      --countries string    The zone's full country list. It replaces the current one: a country or province left out stops shipping through this zone. Omit to only rename. (JSON, @file or -; shape in the help above)
  -h, --help[=true|false]   help for update-zone
      --name string         New zone name. Omit to keep it.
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

