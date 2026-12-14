## hostinger wordpress plugins check-if-woo-commerce-is-installed

Check if WooCommerce is installed

### Synopsis

Check whether WooCommerce is installed on any of your WordPress installations,
or only on the one at the given domain.

```
hostinger wordpress plugins check-if-woo-commerce-is-installed [flags]
```

### Examples

```
  hostinger wordpress plugins check-if-woo-commerce-is-installed
```

### Options

```
      --domain string       Domain of the WordPress installation to check (exact match, not substring). Omit to check all installations.
  -h, --help[=true|false]   help for check-if-woo-commerce-is-installed
```

### Options inherited from parent commands

```
      --config string           Config file (default is $HOME/.hostinger.yaml)
      --dry-run[=true|false]    Print the request as a curl command instead of sending it
  -o, --format string           Output format: table|json|yaml|tree (default: table on a terminal, json when piped)
      --jq string               Filter the JSON response with a jq expression, e.g. '.data[].id'
      --no-input[=true|false]   Never prompt; fail when an argument, flag or confirmation is missing
      --order-id string         Order for commands that act on an order (default: HOSTINGER_ORDER_ID, .hostinger/site.json for hosting, or a prompt)
      --username string         Hosting account for commands that act on an account (default: HOSTINGER_USERNAME, the website from --domain, or .hostinger/site.json)
      --verbose[=true|false]    Print the config file used and each HTTP request to stderr
```

### SEE ALSO

* [hostinger wordpress plugins](hostinger_wordpress_plugins.md)	 - Plugins commands

