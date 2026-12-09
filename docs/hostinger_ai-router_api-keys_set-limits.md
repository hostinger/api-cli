## hostinger ai-router api-keys set-limits

Set AI Router API key limits

### Synopsis

Set the limits of a specified AI Router API key: its daily and monthly spend caps in credits
(1 credit = $0.01), blocked models, expiry date, whether it is the default key and whether unsupported
request parameters are stripped.

Only the fields you send are changed. Send `null` to clear a cap, the blocked models or the expiry.
A key's name cannot be changed.

Use this endpoint to cap spending or restrict models on an existing key.

```
hostinger ai-router api-keys set-limits <key-id> [flags]
```

### Examples

```
  hostinger ai-router api-keys set-limits 42
```

### Options

```
      --blocked-models null                     Model codes this key cannot call, from the AI Router model catalog. Replaces the current list; null clears it
      --budget-daily 0                          Daily spend cap in credits (1 credit = $0.01), at most 10 decimal places. 0 or `null` means unlimited, otherwise at least 1
      --budget-monthly 0                        Monthly spend cap in credits (1 credit = $0.01), at most 10 decimal places. 0 or `null` means unlimited, otherwise at least 1. Must not be below `budget_daily`
      --expires-at null                         When the key stops working, in the future and no later than 2038-01-19T03:14:07Z. null means it never expires
  -h, --help[=true|false]                       help for set-limits
      --is-default[=true|false]                 true makes this the account's default key and unsets the previous one; `false` on the current default key leaves the account without one
      --is-strict-parameter-mode[=true|false]   Strip request parameters the model does not support before it is called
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

* [hostinger ai-router api-keys](hostinger_ai-router_api-keys.md)	 - API keys commands

