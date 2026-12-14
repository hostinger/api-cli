## hostinger ecommerce stores update-quick-link-social-profiles

Update Quick Link social profiles

### Synopsis

Add, change or clear the Facebook, Instagram and TikTok links on the store's Quick Link page. Send a
full HTTP or HTTPS profile URL, or null to remove a link; omitted networks keep their links. Returns
all three saved values. 403: the store has no Quick Link, or delegated access cannot change store
details.

```
hostinger ecommerce stores update-quick-link-social-profiles <store_id> [flags]
```

### Examples

```
  hostinger ecommerce stores update-quick-link-social-profiles store_01J8Z5F8W9K8M4A7B3C2D1E0FG
```

### Options

```
      --facebook string     Full profile URL, or null to remove the link.
  -h, --help[=true|false]   help for update-quick-link-social-profiles
      --instagram string    Full profile URL, or null to remove the link.
      --tiktok string       Full profile URL, or null to remove the link.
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

* [hostinger ecommerce stores](hostinger_ecommerce_stores.md)	 - Stores commands

