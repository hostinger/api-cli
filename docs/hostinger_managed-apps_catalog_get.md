## hostinger managed-apps catalog get

Get catalog app

### Synopsis

Retrieve a catalog app with the variables its .env takes. Each variable's `default` is the value generated
for this virtual machine, such as a fresh access key, or the catalog default.

Use this endpoint to see which variables an app needs before deploying it.

```
hostinger managed-apps catalog get <virtual-machine-id> <catalog-application-id> [flags]
```

### Examples

```
  hostinger managed-apps catalog get 0f9c1d2e-7b4a-4c3d-9e8f-1a2b3c4d5e6f 6
```

### Options

```
  -h, --help[=true|false]   help for get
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

* [hostinger managed-apps catalog](hostinger_managed-apps_catalog.md)	 - Catalog commands

