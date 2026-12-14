## hostinger ecommerce taxes update-tax-region

Update a tax region

### Synopsis

Rename a tax region and replace its countries. `countries` replaces the saved list: a country or
province left out is removed from the region and its shoppers stop paying tax until another region
covers it. Read the region first and send its full list with the change applied. The region's tax
rate is kept. Errors return the upstream code in `message`, as `[Ecommerce:<code>] <reason>`.

JSON flags take inline JSON, @file.json, or - to read stdin. Example values:

  --countries
    [
      {
        "country_code": "us",
        "provinces": [
          "us-ca"
        ]
      }
    ]

```
hostinger ecommerce taxes update-tax-region <store_id> <tax_region_id> [flags]
```

### Examples

```
  hostinger ecommerce taxes update-tax-region store_01J8Z5F8W9K8M4A7B3C2D1E0FG txreg_01K4A6J01SV40DT2NJM1H4CEV8 --countries '[{"country_code":"us","provinces":["us-ca"]}]'
```

### Options

```
      --countries string    The full country list for the region. It replaces the saved list, so include every country to keep. (JSON, @file or -; shape in the help above)
  -h, --help[=true|false]   help for update-tax-region
      --name string         The region name the store owner sees. Omit to keep it.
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

