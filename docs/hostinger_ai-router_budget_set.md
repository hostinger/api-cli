## hostinger ai-router budget set

Set AI Router account budget

### Synopsis

Set the account-wide daily and monthly spend caps in credits (1 credit = $0.01). They apply to all API
keys together, on top of each key's own caps.

Send both fields every time: this replaces both caps. Send `0` or `null` to make a cap unlimited.
The daily cap must not exceed the monthly cap.

Returns 404 until the account has created its first API key.

Use this endpoint to cap what the whole account can spend through the AI Router.

```
hostinger ai-router budget set [flags]
```

### Examples

```
  hostinger ai-router budget set --budget-daily 1050 --budget-monthly 10000
```

### Options

```
      --budget-daily 0      Account-wide daily spend cap in credits (1 credit = $0.01), at most 10 decimal places. 0 or `null` means unlimited, otherwise at least 1
      --budget-monthly 0    Account-wide monthly spend cap in credits (1 credit = $0.01), at most 10 decimal places. 0 or `null` means unlimited, otherwise at least 1. Must not be below `budget_daily`
  -h, --help[=true|false]   help for set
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

* [hostinger ai-router budget](hostinger_ai-router_budget.md)	 - Budget commands

