## hostinger ecommerce orders mark-as-refunded

Mark an order as refunded

### Synopsis

Record a refund the store owner already made outside the store. No money moves and no email is sent.
Only open manual-payment orders flagged with `metadata.manual_refund_required` and not already
refunded are eligible (otherwise 409). Omitting `amount` refunds the remaining balance, or marks the
order refunded if the balance is zero; on a mixed order with cancelled appointments and active
lines, an appointment-cancellation flag refunds the cancelled totals less prior refunds, and any
other flag leaves the order unchanged. A full refund restores stock, discounts and gift card usage.
An amount above the refundable balance returns 400. Returns the order summary. Errors return the
upstream code in `message`, as `[Ecommerce:<code>] <reason>`.

```
hostinger ecommerce orders mark-as-refunded <store_id> <order_id> [flags]
```

### Examples

```
  hostinger ecommerce orders mark-as-refunded store_01J8Z5F8W9K8M4A7B3C2D1E0FG order_01K4A6J01SV40DT2NJM1H4CEV8
```

### Options

```
      --amount int          Amount already refunded, in the smallest currency unit. Omit to refund the remaining balance (see the operation description for mixed orders).
  -h, --help[=true|false]   help for mark-as-refunded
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

