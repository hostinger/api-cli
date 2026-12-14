## hostinger ecommerce integrations sync-products-from-printful

Sync products from Printful

### Synopsis

Start a background sync of the products Printful still lists for the store. New products are added
as active until the store reaches its plan's product limit (the rest are skipped), and are skipped
altogether when the plan does not allow print-on-demand products. Changed products are updated, and
variants removed from a listed product are deleted (the product too once no variants are left). It
returns at once; get the Printful connection to see when it finished. 400 `printful_not_connected`:
Printful is not connected. 400 `printful_reauth_required`: Printful rejected the connection; send
the owner `admin_url` from the Printful connection to reconnect it. 409 `printful_sync_in_progress`:
a sync is already running. Errors return the upstream code in `message`, as `[Ecommerce:<code>]
<reason>`.

```
hostinger ecommerce integrations sync-products-from-printful <store_id> [flags]
```

### Examples

```
  hostinger ecommerce integrations sync-products-from-printful store_01J8Z5F8W9K8M4A7B3C2D1E0FG
```

### Options

```
  -h, --help[=true|false]   help for sync-products-from-printful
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

