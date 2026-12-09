## hostinger ai-router api-keys

API keys commands

```
hostinger ai-router api-keys [flags]
```

### Options

```
  -h, --help[=true|false]   help for api-keys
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

* [hostinger ai-router](hostinger_ai-router.md)	 - AI Router commands
* [hostinger ai-router api-keys create](hostinger_ai-router_api-keys_create.md)	 - Create AI Router API key
* [hostinger ai-router api-keys delete](hostinger_ai-router_api-keys_delete.md)	 - Delete AI Router API key
* [hostinger ai-router api-keys list](hostinger_ai-router_api-keys_list.md)	 - Get AI Router API keys
* [hostinger ai-router api-keys reveal](hostinger_ai-router_api-keys_reveal.md)	 - Reveal AI Router API key
* [hostinger ai-router api-keys rotate](hostinger_ai-router_api-keys_rotate.md)	 - Rotate AI Router API key
* [hostinger ai-router api-keys set-limits](hostinger_ai-router_api-keys_set-limits.md)	 - Set AI Router API key limits

