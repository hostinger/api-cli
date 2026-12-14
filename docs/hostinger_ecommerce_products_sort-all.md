## hostinger ecommerce products sort-all

Sort all products

### Synopsis

Set how the store's All products list (the whole catalogue, not one category) is ordered: `sort`
picks a sort (title, price, inventory, date added or bestsellers) or `custom` for the hand-arranged
order, and `moves` place products right after another one. Choosing a sort keeps the hand-arranged
order, so `custom` brings it back. `moves` act on the order currently shown (the sent `sort`, else
the store's sort, else the hand-arranged order), save the result as the new hand-arranged order and
switch the list to `custom`. Returns the sort now in effect.

JSON flags take inline JSON, @file.json, or - to read stdin. Example values:

  --moves
    [
      {
        "after_id": "string",
        "id": "prod_01K4A6J01SV40DT2NJM1H4CEV8"
      }
    ]

```
hostinger ecommerce products sort-all <store_id> [flags]
```

### Examples

```
  hostinger ecommerce products sort-all store_01J8Z5F8W9K8M4A7B3C2D1E0FG
```

### Options

```
  -h, --help[=true|false]         help for sort-all
      --moves custom              Up to 1000 moves, applied in request order to the order currently shown. Moves save the result as the hand-arranged order and switch the list to custom. IDs not in the list are ignored. (JSON, @file or -; shape in the help above)
      --sort <field>-<asc|desc>   Sort as <field>-<asc|desc>; bestsellers counts units sold in the last 90 days. The hand-arranged order is kept, and `custom` shows it again. (one of: custom, bestsellers-desc, title-asc, title-desc, price-asc, price-desc, inventory-asc, inventory-desc, created-desc, created-asc)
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

