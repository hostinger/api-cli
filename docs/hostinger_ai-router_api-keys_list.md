## hostinger ai-router api-keys list

Get AI Router API keys

### Synopsis

Retrieve all AI Router API keys of your account, newest first, with their spend caps, blocked models
and expiry. Plaintext keys are never included; each key shows a masked version for display.

Use this endpoint to review the keys that can call the AI Router and the limits set on each.

```
hostinger ai-router api-keys list [flags]
```

### Examples

```
  hostinger ai-router api-keys list
```

### Options

```
  -h, --help[=true|false]   help for list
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

