## hostinger wordpress installations check-if-are-valid

Check if WordPress installations are valid

### Synopsis

Check whether one or more WordPress installations are valid. An installation
is valid when WordPress core is intact: its files are present and WordPress
loads with plugins and themes skipped.

An error in a plugin or theme does not make an installation invalid, so a
website that answers with an error can still be valid. To look for such an
error, read the website's error log with
GET /api/hosting/v1/accounts/{username}/websites/{domain}/error-logs.

Provide the WordPress installation (software) identifiers in the body. They
can be obtained from GET /api/hosting/v1/wordpress/installations (the `id`
field).

The hosting account can be given as [username] or left out, in which case it comes from --username, HOSTINGER_USERNAME, the website named by --domain or HOSTINGER_DOMAIN, the .hostinger/site.json written by `hostinger up` or `hostinger link`, default_domain in the config file, or a prompt when run in a terminal.

```
hostinger wordpress installations check-if-are-valid [username] [flags]
```

### Examples

```
  hostinger wordpress installations check-if-are-valid u123456789 --software-ids 123,456
```

### Options

```
      --force[=true|false]     Run a fresh check of WordPress core instead of using the cached result. Set to true when troubleshooting, because the cached result can be outdated.
  -h, --help[=true|false]      help for check-if-are-valid
      --software-ids strings   WordPress installation (software) identifiers to check.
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

* [hostinger wordpress installations](hostinger_wordpress_installations.md)	 - Installations commands

