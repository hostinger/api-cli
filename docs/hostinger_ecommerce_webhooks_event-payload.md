## hostinger ecommerce webhooks event-payload

Get an ecommerce webhook event payload

### Synopsis

Return the full event envelope captured when the event happened, byte for byte as stored. For a truncated
delivery this is the full payload its pointer refers to. Never rebuilt from current product or order
state. Payloads are kept for 30 days after the event; reading does not extend that. 404
webhook_event_not_found. 410 webhook_payload_expired: the 30-day retention has ended. 503
webhook_payload_unavailable: retry later. Errors return the upstream code in `message`, as
`[Ecommerce:<code>] <reason>`.

```
hostinger ecommerce webhooks event-payload <store_id> <event_id> [flags]
```

### Examples

```
  hostinger ecommerce webhooks event-payload store_01J8Z5F8W9K8M4A7B3C2D1E0FG msg_01J8Z5F8W9K8M4A7B3C2D1E0FG
```

### Options

```
  -h, --help[=true|false]   help for event-payload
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

