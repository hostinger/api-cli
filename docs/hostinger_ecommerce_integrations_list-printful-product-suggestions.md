## hostinger ecommerce integrations list-printful-product-suggestions

List Printful product suggestions

### Synopsis

List up to three of Printful's bestselling catalog products, one per category, with their image,
colors and sizes. The list is empty when the store has not connected Printful or Printful cannot be
reached. Products cannot be designed or added through the API: the owner designs them in Printful,
then a Printful product sync brings them into the store.

```
hostinger ecommerce integrations list-printful-product-suggestions <store_id> [flags]
```

### Examples

```
  hostinger ecommerce integrations list-printful-product-suggestions store_01J8Z5F8W9K8M4A7B3C2D1E0FG
```

### Options

```
  -h, --help[=true|false]   help for list-printful-product-suggestions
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

