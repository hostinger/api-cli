## hostinger domains folders

Folders commands

```
hostinger domains folders [flags]
```

### Options

```
  -h, --help[=true|false]   help for folders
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

* [hostinger domains](hostinger_domains.md)	 - Domains commands
* [hostinger domains folders add-to](hostinger_domains_folders_add-to.md)	 - Add domains to folder
* [hostinger domains folders create](hostinger_domains_folders_create.md)	 - Create domain folder
* [hostinger domains folders delete](hostinger_domains_folders_delete.md)	 - Delete domain folder
* [hostinger domains folders list](hostinger_domains_folders_list.md)	 - Get domain folder list
* [hostinger domains folders remove-from](hostinger_domains_folders_remove-from.md)	 - Remove domains from folder
* [hostinger domains folders update](hostinger_domains_folders_update.md)	 - Update domain folder

