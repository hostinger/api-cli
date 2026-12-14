## hostinger ecommerce taxes create-tax-region

Create a tax region

### Synopsis

Create a tax region for countries no other region of the store covers, with codes from the tax
region countries list. The region charges no tax until its rate is set. 400: a country not allowed
in tax regions (tax_region_country_not_allowed), or a country or province already in another region.
Errors return the upstream code in `message`, as `[Ecommerce:<code>] <reason>`.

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
hostinger ecommerce taxes create-tax-region <store_id> [flags]
```

### Examples

```
  hostinger ecommerce taxes create-tax-region store_01J8Z5F8W9K8M4A7B3C2D1E0FG --countries '[{"country_code":"us","provinces":["us-ca"]}]' --name 'European Union'
```

### Options

```
      --countries string    The countries in the region, each once. A country or province can be in only one region of the store. (JSON, @file or -; shape in the help above)
  -h, --help[=true|false]   help for create-tax-region
      --name string         The region name the store owner sees.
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

