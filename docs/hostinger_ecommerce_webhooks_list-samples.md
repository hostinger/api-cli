## hostinger ecommerce webhooks list-samples

List ecommerce webhook samples

### Synopsis

Build example events of one type from the store's newest matching orders, fulfillments or products,
shaped exactly like real deliveries, for setting up an integration. Orders match by state:
`order.paid` by captured or refunded payment, `order.refunded` by refunded payment,
`order.cancelled` by cancellation, `order.fulfilled` by fulfilled, shipped or returned fulfillment
status; `fulfillment.cancelled` by cancelled fulfillments; `product.deleted` by deleted products,
with only their ID. When nothing matches, returns one static example with this store's ID. Samples
are unsigned and not stored: nothing is sent, no delivery history is added, and `data` is always
complete.

```
hostinger ecommerce webhooks list-samples <store_id> [flags]
```

### Examples

```
  hostinger ecommerce webhooks list-samples store_01J8Z5F8W9K8M4A7B3C2D1E0FG --type order.paid
```

### Options

```
  -h, --help[=true|false]   help for list-samples
      --limit int           Maximum samples to return (1-10, default 3). The static example is always a single sample.
      --type string         Catalog event type to sample. (one of: order.placed, order.paid, order.cancelled, order.refunded, order.fulfilled, fulfillment.created, fulfillment.updated, fulfillment.cancelled, product.created, product.updated, product.deleted)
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

* [hostinger ecommerce webhooks](hostinger_ecommerce_webhooks.md)	 - Webhooks commands

