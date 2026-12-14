## hostinger ecommerce integrations printful-connection

Get Printful connection

### Synopsis

Report whether the store is connected to Printful (print on demand) and the product sync status of
each connection. Printful cannot be connected through the API: when `connected` is false, or a
connection has `requires_reauth` true, send the owner `admin_url` to connect or reconnect it in the
store admin, then call this again to confirm. Call it after starting a Printful product sync to see
when the sync finished.

```
hostinger ecommerce integrations printful-connection <store_id> [flags]
```

### Examples

```
  hostinger ecommerce integrations printful-connection store_01J8Z5F8W9K8M4A7B3C2D1E0FG
```

### Options

```
  -h, --help[=true|false]   help for printful-connection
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

* [hostinger ecommerce integrations](hostinger_ecommerce_integrations.md)	 - Integrations commands

