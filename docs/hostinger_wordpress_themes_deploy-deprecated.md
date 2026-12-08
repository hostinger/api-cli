## hostinger wordpress themes deploy-deprecated

Deploy WordPress theme

### Synopsis

Deprecated: use `POST /api/hosting/v2/accounts/{username}/websites/{domain}/wordpress/themes/deploy` instead.

Deploy a WordPress theme from an already uploaded directory.

This endpoint allows you to deploy a WordPress theme that has been uploaded to the website's directory.
The theme can be optionally activated after deployment.

The website can be given as [domain] (the account username is looked up), as <username> <domain>, or left out, in which case it comes from --domain, HOSTINGER_DOMAIN, the .hostinger/site.json written by `hostinger up` or `hostinger link`, the default_domain in the config file, or a prompt when run in a terminal.

```
hostinger wordpress themes deploy-deprecated [domain] [flags]
```

### Examples

```
  hostinger wordpress themes deploy-deprecated mydomain.tld --slug twentytwentyone --theme-path twentytwentyone-new
```

### Options

```
  -h, --help[=true|false]           help for deploy-deprecated
      --is-activated[=true|false]   Whether to activate the theme after deployment
      --slug string                 Slug of the theme
      --theme-path string           Relative path to the theme directory from wp-content/themes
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

* [hostinger wordpress themes](hostinger_wordpress_themes.md)	 - Themes commands

