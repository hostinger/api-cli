## hostinger ecommerce shipping create-zone

Create a shipping zone

### Synopsis

Create a shipping zone for countries or provinces no zone of the store covers yet, with one flat
rate at `price` charged in the store's default currency. Omit `provinces` to cover the whole
country. Other zones are not changed. A country or province can belong to only one zone: one already
covered returns 409 shipping_zone_country_taken and nothing is created; list the shipping zones to
see which zone covers it. Errors return the upstream code in `message`, as `[Ecommerce:<code>]
<reason>`.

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
hostinger ecommerce shipping create-zone <store_id> [flags]
```

### Examples

```
  hostinger ecommerce shipping create-zone store_01J8Z5F8W9K8M4A7B3C2D1E0FG --countries '[{"country_code":"de","provinces":["ca-bc"]}]' --name Europe --price 500
```

### Options

```
      --countries string    Countries the zone ships to. A country or province can belong to only one zone of the store. (JSON, @file or -; shape in the help above)
  -h, --help[=true|false]   help for create-zone
      --name string         Zone name the store owner sees in the admin.
      --price int           Price of the zone's first flat rate in the smallest currency unit (e.g. cents). 0 is free shipping.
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

