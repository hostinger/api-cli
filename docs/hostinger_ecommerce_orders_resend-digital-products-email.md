## hostinger ecommerce orders resend-digital-products-email

Resend order digital products email

### Synopsis

Email the customer of one paid order the download links of its digital products again, with fresh
links, to the address on the order and in the language they checked out in. Sends only the digital
products email, never the order confirmation, and cannot send to another address. An email cannot be
unsent. 409 codes: order_email_missing, order_digital_items_missing, order_not_paid (unpaid,
refunded or canceled). 429 order_digital_email_resend_rate_limited: at most 5 resends per order in
10 minutes; wait instead of retrying. Returns the address the email was sent to. Errors return the
upstream code in `message`, as `[Ecommerce:<code>] <reason>`.

```
hostinger ecommerce orders resend-digital-products-email <store_id> <order_id> [flags]
```

### Examples

```
  hostinger ecommerce orders resend-digital-products-email store_01J8Z5F8W9K8M4A7B3C2D1E0FG order_01K4A6J01SV40DT2NJM1H4CEV8
```

### Options

```
  -h, --help[=true|false]   help for resend-digital-products-email
  -y, --yes[=true|false]    Skip the confirmation prompt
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

