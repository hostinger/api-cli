## hostinger billing

Billing commands

```
hostinger billing [flags]
```

### Options

```
  -h, --help[=true|false]   help for billing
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

* [hostinger](hostinger.md)	 - Hostinger API Command Line Interface
* [hostinger billing catalog](hostinger_billing_catalog.md)	 - Catalog commands
* [hostinger billing orders](hostinger_billing_orders.md)	 - Orders commands
* [hostinger billing payment-methods](hostinger_billing_payment-methods.md)	 - Payment methods commands
* [hostinger billing promotions](hostinger_billing_promotions.md)	 - Promotions commands
* [hostinger billing subscriptions](hostinger_billing_subscriptions.md)	 - Subscriptions commands

