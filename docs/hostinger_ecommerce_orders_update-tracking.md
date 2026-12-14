## hostinger ecommerce orders update-tracking

Update order tracking

### Synopsis

Replace the tracking numbers and URLs of one fulfilment of an order. Use it to add or correct
tracking after fulfilment instead of cancelling and fulfilling again, which emails the customer a
second shipping confirmation. `tracking` is the complete list: numbers left out are removed. The
customer is emailed the new tracking unless `notify_customer` is false. Omit `fulfillment_id` unless
the order has several fulfilments that are not canceled (otherwise 409); take the ID from the order
detail `fulfillments`. Tracking that TikTok Shop, Shiprocket, Printful or a bought shipping label
supplies cannot be edited (409). Returns the updated order detail. Errors return the upstream code
in `message`, as `[Ecommerce:<code>] <reason>`.

JSON flags take inline JSON, @file.json, or - to read stdin. Example values:

  --tracking
    [
      {
        "tracking_number": "1Z999AA10123456784",
        "url": "https://track.example.com/1Z999AA10123456784"
      }
    ]

```
hostinger ecommerce orders update-tracking <store_id> <order_id> [flags]
```

### Examples

```
  hostinger ecommerce orders update-tracking store_01J8Z5F8W9K8M4A7B3C2D1E0FG order_01K4A6J01SV40DT2NJM1H4CEV8 --tracking @tracking.json
```

### Options

```
      --fulfillment-id fulfillments[].id   The fulfilment to update, from the order detail fulfillments[].id. Omit when the order has exactly one fulfilment that is not canceled.
  -h, --help[=true|false]                  help for update-tracking
      --notify-customer[=true|false]       Whether to email the customer about the tracking change. Defaults to true.
      --tracking string                    The fulfilment's complete tracking list. It replaces the current one. (JSON, @file or -; shape in the help above)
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

