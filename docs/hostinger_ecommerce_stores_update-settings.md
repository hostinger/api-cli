## hostinger ecommerce stores update-settings

Update store settings

### Synopsis

Change the store's legal company name, contact email, language, business address, invoice logo or
measurement system. Send at least one field; omitted fields keep their values. In `company_address`
only the sent fields change, and null clears one. The store name (rename the store instead) and the
store country cannot be changed here. The contact email receives order notifications and is shown to
shoppers. Returns the store details after the change. 400: the logo is not an image on the store
CDN, the email is refused, or the store has no contact email yet and none was sent. 403: delegated
access cannot change store details. Errors return the upstream code in `message`, as
`[Ecommerce:<code>] <reason>`.

JSON flags take inline JSON, @file.json, or - to read stdin. Example values:

  --company-address
    {
      "address_1": "1 Main St",
      "city": "Vilnius",
      "phone": "+37060000000",
      "postal_code": "01100",
      "province_code": "string"
    }

```
hostinger ecommerce stores update-settings <store_id> [flags]
```

### Examples

```
  hostinger ecommerce stores update-settings store_01J8Z5F8W9K8M4A7B3C2D1E0FG
```

### Options

```
      --company-address string      Business address fields to change; omitted fields keep their values, null clears one. The country cannot be changed. (JSON, @file or -; shape in the help above)
      --company-email string        Store contact email. Order notifications go to it and shoppers see it.
      --company-name string         Legal company name printed on invoices.
  -h, --help[=true|false]           help for update-settings
      --invoice-logo-url string     Logo URL: an https image already on the store CDN. Send null or an empty string to remove the logo.
      --language EN                 Store language: a code as returned (e.g. EN, `SA`) or a lowercase ISO 639-1 code, e.g. `ar` (Arabic, saved as `SA`).
      --measurement-system string   Unit system for product weights and dimensions. (one of: metric, imperial)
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

* [hostinger ecommerce stores](hostinger_ecommerce_stores.md)	 - Stores commands

