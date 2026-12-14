## hostinger ecommerce integrations disconnect-printful

Disconnect Printful

### Synopsis

Disconnect Printful from the store and permanently delete the store's Printful products, so shoppers
can no longer buy them. Orders already placed are kept. Reconnecting in the store admin and syncing
brings back only the products that still exist in Printful. Succeeds with `connected: false` also
when the store was not connected. 403: delegated access cannot disconnect Printful.

```
hostinger ecommerce integrations disconnect-printful <store_id> [flags]
```

### Examples

```
  hostinger ecommerce integrations disconnect-printful store_01J8Z5F8W9K8M4A7B3C2D1E0FG
```

### Options

```
  -h, --help[=true|false]   help for disconnect-printful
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

* [hostinger ecommerce integrations](hostinger_ecommerce_integrations.md)	 - Integrations commands

