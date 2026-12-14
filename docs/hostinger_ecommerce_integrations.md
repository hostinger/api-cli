## hostinger ecommerce integrations

Integrations commands

```
hostinger ecommerce integrations [flags]
```

### Options

```
  -h, --help[=true|false]   help for integrations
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

* [hostinger ecommerce](hostinger_ecommerce.md)	 - Ecommerce commands
* [hostinger ecommerce integrations disconnect-printful](hostinger_ecommerce_integrations_disconnect-printful.md)	 - Disconnect Printful
* [hostinger ecommerce integrations list-printful-product-suggestions](hostinger_ecommerce_integrations_list-printful-product-suggestions.md)	 - List Printful product suggestions
* [hostinger ecommerce integrations printful-connection](hostinger_ecommerce_integrations_printful-connection.md)	 - Get Printful connection
* [hostinger ecommerce integrations sync-products-from-printful](hostinger_ecommerce_integrations_sync-products-from-printful.md)	 - Sync products from Printful

