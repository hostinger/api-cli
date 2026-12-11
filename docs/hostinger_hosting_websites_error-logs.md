## hostinger hosting websites error-logs

Get website error logs

### Synopsis

Returns the most recent lines of the website's web server error log, such as PHP errors and
failed requests, most recent last. Use it to find out why a website answers with an error,
for example HTTP 500.

`limit` counts lines, and one PHP fatal error takes four of them. A website with nothing
logged returns an empty `logs` list. PHP errors are logged only while the `log_errors` PHP
option of the website is on; turn it on by sending `{"options": {"log_errors": "On"}}` to
PATCH /api/hosting/v1/accounts/{username}/websites/{domain}/php/options.

Lines are returned as logged and can hold visitor IP addresses and request paths.

The website can be given as [domain] (the account username is looked up), as <username> <domain>, or left out, in which case it comes from --domain, HOSTINGER_DOMAIN, the .hostinger/site.json written by `hostinger up` or `hostinger link`, the default_domain in the config file, or a prompt when run in a terminal.

```
hostinger hosting websites error-logs [domain] [flags]
```

### Examples

```
  hostinger hosting websites error-logs mydomain.tld
```

### Options

```
  -h, --help[=true|false]   help for error-logs
      --limit int           How many of the most recent lines to return. (default 100)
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

* [hostinger hosting websites](hostinger_hosting_websites.md)	 - Websites commands

