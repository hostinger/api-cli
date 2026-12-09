## hostinger ai-router api-keys reveal

Reveal AI Router API key

### Synopsis

Retrieve the plaintext value of a specified AI Router API key in `api_key`.

Returns 404 when the key does not exist or its plaintext value is not stored. A key without a stored
plaintext value has `masked_api_key` set to `null` in the key list; rotate it to get a new plaintext value.

Use this endpoint to copy an existing key into another application or integration.

```
hostinger ai-router api-keys reveal <key-id> [flags]
```

### Examples

```
  hostinger ai-router api-keys reveal 42
```

### Options

```
  -h, --help[=true|false]   help for reveal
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

