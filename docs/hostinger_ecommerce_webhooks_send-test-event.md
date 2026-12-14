## hostinger ecommerce webhooks send-test-event

Send a test ecommerce webhook event

### Synopsis

Send one signed test event with static example content to the endpoint's saved URL and return the
receiver's answer with the exact payload sent. This is a real HTTP request that can trigger the
receiver's automation. Signed like real deliveries, with every live signing secret. Disabled
endpoints can be tested; testing never enables an endpoint, changes its health, retries, or adds
delivery history. A receiver failure or timeout is reported in `test.error` with status 200. 409
codes: webhook_endpoint_revoked, webhook_store_inactive. 429 webhook_test_rate_limited: ten tests
per endpoint per minute; retry after `Retry-After` seconds. 503 webhook_test_unavailable: retry
later. Errors return the upstream code in `message`, as `[Ecommerce:<code>] <reason>`.

```
hostinger ecommerce webhooks send-test-event <store_id> <endpoint_id> [flags]
```

### Examples

```
  hostinger ecommerce webhooks send-test-event store_01J8Z5F8W9K8M4A7B3C2D1E0FG whep_01J8Z5F8W9K8M4A7B3C2D1E0FG
```

### Options

```
  -h, --help[=true|false]   help for send-test-event
      --type string         Event type of the test event; any catalog type. Defaults to the endpoint's first subscribed type. (one of: order.placed, order.paid, order.cancelled, order.refunded, order.fulfilled, fulfillment.created, fulfillment.updated, fulfillment.cancelled, product.created, product.updated, product.deleted)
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

