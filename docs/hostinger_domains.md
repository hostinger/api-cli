## hostinger domains

Domains commands

```
hostinger domains [flags]
```

### Options

```
  -h, --help[=true|false]   help for domains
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

* [hostinger](hostinger.md)	 - Hostinger API Command Line Interface
* [hostinger domains availability](hostinger_domains_availability.md)	 - Availability commands
* [hostinger domains folders](hostinger_domains_folders.md)	 - Folders commands
* [hostinger domains forwarding](hostinger_domains_forwarding.md)	 - Forwarding commands
* [hostinger domains move](hostinger_domains_move.md)	 - Move commands
* [hostinger domains portfolio](hostinger_domains_portfolio.md)	 - Portfolio commands
* [hostinger domains transfer](hostinger_domains_transfer.md)	 - Transfer commands
* [hostinger domains verifications](hostinger_domains_verifications.md)	 - Verifications commands
* [hostinger domains whois](hostinger_domains_whois.md)	 - WHOIS commands

