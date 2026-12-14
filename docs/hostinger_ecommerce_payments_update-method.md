## hostinger ecommerce payments update-method

Update a payment method

### Synopsis

Change settings on one of the store's payment methods. Send only the fields to change. `title`,
`description` and `method_type` apply to manual methods only; `express_checkout_enabled` and
`apple_pay_enabled` apply to Stripe only; any other mix returns 400. Switching express checkout on
also switches Apple Pay on, and Apple Pay cannot be on while express checkout is off (409). Apple
Pay shows only on store domains Apple has verified; sending `apple_pay_enabled: true` again
registers the domains in `apple_pay.inactive_domains` again. It does not switch a method on or off
and cannot change gateway credentials or accounts. 502: Stripe could not complete the payment domain
setup; retry shortly. Errors return the upstream code in `message`, as `[Ecommerce:<code>]
<reason>`.

```
hostinger ecommerce payments update-method <store_id> <store_payment_provider_id> [flags]
```

### Examples

```
  hostinger ecommerce payments update-method store_01J8Z5F8W9K8M4A7B3C2D1E0FG storepp_01J8Z5F8W9K8M4A7B3C2D1E0FG
```

### Options

```
      --apple-pay-enabled[=true|false]          Stripe only. Offers Apple Pay among the express checkout wallets; needs express checkout on.
      --description string                      Instructions shown to shoppers who pick this method, such as bank details. Plain text or simple HTML.
      --express-checkout-enabled[=true|false]   Stripe only. True shows wallet buttons such as Apple Pay and Google Pay at checkout.
  -h, --help[=true|false]                       help for update-method
      --method-type string                      What kind of offline payment this is. (one of: custom, cash-on-delivery, bank-deposit-wire-transfer)
      --title string                            The name shoppers see at checkout, such as "Cash on delivery".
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

* [hostinger ecommerce payments](hostinger_ecommerce_payments.md)	 - Payments commands

