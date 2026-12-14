## hostinger ecommerce stores set-tax-model

Set store tax model

### Synopsis

Set how the store collects tax: `included_in_product_price` (the shopper pays the product price and
the tax is part of it) or `calculated_on_top` (tax is added as a separate line at checkout). It
applies to the rates of the store's tax regions; shoppers outside every region pay no tax either
way. Open checkouts pick up the change when their items, address, discounts or shipping change;
placed orders keep their totals. Returns the store details after the change. 403: delegated access
cannot change the tax model.

```
hostinger ecommerce stores set-tax-model <store_id> [flags]
```

### Examples

```
  hostinger ecommerce stores set-tax-model store_01J8Z5F8W9K8M4A7B3C2D1E0FG --tax-model included_in_product_price
```

### Options

```
  -h, --help[=true|false]                     help for set-tax-model
      --tax-model included_in_product_price   included_in_product_price: the tax is part of the product price. `calculated_on_top`: tax is added as a separate line at checkout. (one of: included_in_product_price, calculated_on_top)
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

