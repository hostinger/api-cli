## hostinger ecommerce products create-export-link

Create product export link

### Synopsis

Create a download link for a CSV of every product in the store, in any status or type, with one row
per variant, for a backup, a spreadsheet copy or moving the catalogue elsewhere. The export always
covers the whole store and cannot be filtered; editing the file changes nothing in the store. The
link works for 15 minutes and at most 3 downloads. 429 product_export_cooldown: an export link was
created moments ago or an export is downloading; try again later instead of retrying in a loop.
Errors return the upstream code in `message`, as `[Ecommerce:<code>] <reason>`.

```
hostinger ecommerce products create-export-link <store_id> [flags]
```

### Examples

```
  hostinger ecommerce products create-export-link store_01J8Z5F8W9K8M4A7B3C2D1E0FG
```

### Options

```
  -h, --help[=true|false]   help for create-export-link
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

* [hostinger ecommerce products](hostinger_ecommerce_products.md)	 - Products commands

