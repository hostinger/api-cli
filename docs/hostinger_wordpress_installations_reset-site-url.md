## hostinger wordpress installations reset-site-url

Reset WordPress site URL

### Synopsis

Resets the site URL of the WordPress installation: `site_url` and `home` are set to the
domain and directory the installation is registered on. Use it when the site still links to
another domain, for example after a domain change or a migration. It cannot be undone, so do
not reset a site that is deliberately served from another domain. A disabled (suspended)
account is refused.

When the old address is on another domain, it is also replaced across the database of the
site. When the old address is on the domain of the installation and only its directory
differs, the database content is left as it is. Nothing changes when neither of the two
values is a valid URL.

The request is accepted and the reset runs afterwards; no result is returned. Confirm it
after a minute or two with GET /api/hosting/v1/accounts/{username}/wordpress/{software}/site-url:
`site_url` and `home` then hold the domain and directory of the installation. If they have
not changed after a few minutes, the reset did not apply and can be run again. That
operation confirms the two values only: the database content is replaced after them and the
outcome of that replacement is not reported.

Provide the WordPress installation (software) identifier in the path. It can be obtained
from GET /api/hosting/v1/wordpress/installations (the `id` field).

The hosting account can be given as [username] or left out, in which case it comes from --username, HOSTINGER_USERNAME, the website named by --domain or HOSTINGER_DOMAIN, the .hostinger/site.json written by `hostinger up` or `hostinger link`, default_domain in the config file, or a prompt when run in a terminal.

```
hostinger wordpress installations reset-site-url [username] <software> [flags]
```

### Examples

```
  hostinger wordpress installations reset-site-url u123456789 1232456789
```

### Options

```
  -h, --help[=true|false]   help for reset-site-url
  -y, --yes[=true|false]    Skip the confirmation prompt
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

