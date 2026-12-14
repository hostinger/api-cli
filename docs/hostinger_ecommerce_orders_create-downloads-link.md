## hostinger ecommerce orders create-downloads-link

Create order downloads link

### Synopsis

Return a link to the buyer's download page for one order with digital products, to see what the
buyer sees or to paste into a reply to them. Sends nothing. The page shows the order's real state:
its files when paid, otherwise that it is not paid, refunded or canceled. Each file's download
period counts from when this link is created. The link works for one year and anyone with it can
download the files. 409 order_digital_items_missing: the order has no digital products. Errors
return the upstream code in `message`, as `[Ecommerce:<code>] <reason>`.

```
hostinger ecommerce orders create-downloads-link <store_id> <order_id> [flags]
```

### Examples

```
  hostinger ecommerce orders create-downloads-link store_01J8Z5F8W9K8M4A7B3C2D1E0FG order_01K4A6J01SV40DT2NJM1H4CEV8
```

### Options

```
  -h, --help[=true|false]   help for create-downloads-link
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

* [hostinger ecommerce orders](hostinger_ecommerce_orders.md)	 - Orders commands

