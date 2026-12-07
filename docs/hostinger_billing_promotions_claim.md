## hostinger billing promotions claim

Claim promotion

### Synopsis

Claims a promotion for the current account and creates a trial subscription.
This creates a real subscription; confirm with the user before calling.

Use a `code` from the claimable promotion list endpoint (#tag/billing-promotions).
An invalid, expired or fully redeemed code, or one this account has already claimed
as many times as the promotion allows, is rejected with `422`.

The response is the new trial subscription; `trial_ends_at` is when the trial ends.
It then also appears in the subscription list endpoint (#tag/billing-subscriptions).

Use this endpoint to start a free trial from a promotion.

```
hostinger billing promotions claim <promotion-code> [flags]
```

### Examples

```
  hostinger billing promotions claim K9OTUCBMLWEE
```

### Options

```
  -h, --help[=true|false]   help for claim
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

* [hostinger billing promotions](hostinger_billing_promotions.md)	 - Promotions commands

