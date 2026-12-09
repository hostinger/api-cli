## hostinger ai-router api-keys create

Create AI Router API key

### Synopsis

Create a new AI Router API key, optionally with daily and monthly spend caps in credits
(1 credit = $0.01), blocked models and an expiry date.

The response contains the plaintext key in `api_key`. Store it securely: pass it as a Bearer token in
the `Authorization` header of your AI Router requests. The first key of an account becomes its
default key. An account can have up to 256 keys.

Use this endpoint to give an application or teammate its own key to the AI Router.

```
hostinger ai-router api-keys create [flags]
```

### Examples

```
  hostinger ai-router api-keys create --name Production
```

### Options

```
      --blocked-models strings                  Model codes this key cannot call, from the AI Router model catalog
      --budget-daily 0                          Daily spend cap in credits (1 credit = $0.01), at most 10 decimal places. 0 or `null` means unlimited, otherwise at least 1
      --budget-monthly 0                        Monthly spend cap in credits (1 credit = $0.01), at most 10 decimal places. 0 or `null` means unlimited, otherwise at least 1
      --expires-at null                         When the key stops working, in the future and no later than 2038-01-19T03:14:07Z. null means it never expires
  -h, --help[=true|false]                       help for create
      --is-strict-parameter-mode[=true|false]   Strip request parameters the model does not support before it is called
      --name string                             API key name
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

