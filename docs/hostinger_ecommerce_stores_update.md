## hostinger ecommerce stores update

Update store

### Synopsis

Update a store. Only the name can be changed for now: it is trimmed and must be 1-255 characters;
no other store field changes. To change the legal company name or contact details, update the store
details instead. Plans are managed in hPanel only.

```
hostinger ecommerce stores update <store_id> [flags]
```

### Examples

```
  hostinger ecommerce stores update store_01J8Z5F8W9K8M4A7B3C2D1E0FG --name 'My Store'
```

### Options

```
  -h, --help[=true|false]   help for update
      --name string         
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

