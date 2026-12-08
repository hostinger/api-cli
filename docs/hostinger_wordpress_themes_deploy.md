## hostinger wordpress themes deploy

Deploy WordPress theme

### Synopsis

Deploy a WordPress theme from an already uploaded directory.

This endpoint allows you to deploy a WordPress theme that has been uploaded to the website's directory.
The theme can be optionally activated after deployment.

This operation is asynchronous: the 202 response means the deploy is queued, not
finished, and returns a `job_id`. Poll GET /api/hosting/v1/jobs/{job_id} every few
seconds until `status` is `succeeded`, or `failed` with the reason in
`error.message`.

Returns 409 with a `job_id` while a deploy of the same theme to the same website
is already queued or running. Poll that job until it finishes, then retry the
request.

The website can be given as [domain] (the account username is looked up), as <username> <domain>, or left out, in which case it comes from --domain, HOSTINGER_DOMAIN, the .hostinger/site.json written by `hostinger up` or `hostinger link`, the default_domain in the config file, or a prompt when run in a terminal.

```
hostinger wordpress themes deploy [domain] [flags]
```

### Examples

```
  hostinger wordpress themes deploy mydomain.tld --slug twentytwentyone --theme-path twentytwentyone-new
```

### Options

```
  -h, --help[=true|false]           help for deploy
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

