## hostinger domains folders add-to

Add domains to folder

### Synopsis

Add domains to a domain folder.

A domain is in one of your folders at a time: adding it to this folder removes it from your other folders.
Domains that are not in your portfolio are skipped.

Use this endpoint to group domains of the portfolio in a folder.

```
hostinger domains folders add-to <folder-id> [flags]
```

### Examples

```
  hostinger domains folders add-to 1234 --domains value
```

### Options

```
      --domains strings     Domain names
  -h, --help[=true|false]   help for add-to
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

* [hostinger domains folders](hostinger_domains_folders.md)	 - Folders commands

