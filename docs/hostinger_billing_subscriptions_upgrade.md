## hostinger billing subscriptions upgrade

Upgrade subscription

### Synopsis

Upgrade a subscription to another plan and charge the difference.
This places a real order and charges the payment method. First call the
upgrade estimate endpoint (#tag/billing-subscriptions) with the same
request, show the customer its `amount_due`, and get their confirmation
before calling.

Use an `item_price_id` from the subscription's `upgrade_prices` in the
subscription list endpoint (#tag/billing-subscriptions).

If no payment method is provided, your default payment method will be used automatically.

The order uses the plan's standard upgrade price. Personal offers shown
in hPanel do not apply to upgrades made through the API.

A target plan outside `upgrade_prices`, a cancelled subscription, one with
unpaid invoices, or an invalid coupon is rejected with `422`.

If the response is `202 Accepted`, the payment is still being processed and the upgrade will
complete asynchronously once the payment is confirmed.

Use this endpoint to move a subscription to a higher plan.

JSON flags take inline JSON, @file.json, or - to read stdin. Example values:

  --coupons
    [
      "Coupon 3"
    ]

```
hostinger billing subscriptions upgrade <subscription-id> [flags]
```

### Examples

```
  hostinger billing subscriptions upgrade Cxy353Uhl1xC54pG6 --item-price-id hostingercom-vps-kvm4-usd-1m
```

### Options

```
      --coupons string                 Discount coupon codes. At most one, and it must be valid for upgrades (JSON, @file or -; shape in the help above)
  -h, --help[=true|false]              help for upgrade
      --item-price-id upgrade_prices   Price item ID of the target plan, one of the subscription's upgrade_prices
      --payment-method-id int          Payment method ID, default will be used if not provided
      --quantity int                   Quantity of the target plan. Defaults to 1; it cannot be lower than the current quantity
  -y, --yes[=true|false]               Skip the confirmation prompt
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

* [hostinger billing subscriptions](hostinger_billing_subscriptions.md)	 - Subscriptions commands

