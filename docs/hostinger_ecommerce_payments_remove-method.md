## hostinger ecommerce payments remove-method

Remove a payment method

### Synopsis

Remove one of the store's payment methods so shoppers can no longer pay with it. A removed gateway
such as Stripe is disconnected and only the owner can reconnect it; a removed manual method loses
its title and instructions. This cannot be undone. Removing the last method that can take money
returns 409; the test method never counts as one. `store_can_take_payments: false` in the response
means the store can no longer take money. 502: a gateway account status could not be read, so
nothing was removed; retry shortly. Errors return the upstream code in `message`, as
`[Ecommerce:<code>] <reason>`.

```
hostinger ecommerce payments remove-method <store_id> <store_payment_provider_id> [flags]
```

### Examples

```
  hostinger ecommerce payments remove-method store_01J8Z5F8W9K8M4A7B3C2D1E0FG storepp_01J8Z5F8W9K8M4A7B3C2D1E0FG
```

### Options

```
  -h, --help[=true|false]   help for remove-method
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

* [hostinger ecommerce payments](hostinger_ecommerce_payments.md)	 - Payments commands

