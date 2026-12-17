## hostinger ai-router api-keys rotate

Rotate AI Router API key

### Synopsis

Generate a new plaintext value for a specified AI Router API key, keeping its name, limits and ID.

The current key stops working immediately: every request made with it is rejected from then on. This
cannot be undone, and the old key cannot be restored. The response contains the new plaintext key in
`api_key`; update every application that used the old key.

Use this endpoint to replace a key that may have leaked.

```
hostinger ai-router api-keys rotate <key-id> [flags]
```

### Examples

```
  hostinger ai-router api-keys rotate 42
```

### Options

```
  -h, --help[=true|false]   help for rotate
  -y, --yes[=true|false]    Skip the confirmation prompt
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

