## hostinger hosting git auto-deployment-logs

Get Git auto-deployment logs

### Synopsis

Returns the log of a Git auto-deployment from `List Git auto-deployments`. Read it when a
deployment failed to see which step broke. `logs` is null when no log is available for the
deployment.

Returns 404 when the deployment does not belong to the website. Limited to 30 calls per minute
(429 above that). To wait for a deployment, poll
`List Git auto-deployments` and read the log once `state` is `failed`.

The website can be given as [domain] (the account username is looked up), as <username> <domain>, or left out, in which case it comes from --domain, HOSTINGER_DOMAIN, the .hostinger/site.json written by `hostinger up` or `hostinger link`, the default_domain in the config file, or a prompt when run in a terminal.

```
hostinger hosting git auto-deployment-logs [domain] <uuid> [flags]
```

### Examples

```
  hostinger hosting git auto-deployment-logs mydomain.tld 019da87a-290a-711e-8c46-522c2c20dd4e
```

### Options

```
  -h, --help[=true|false]   help for auto-deployment-logs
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

* [hostinger hosting git](hostinger_hosting_git.md)	 - Git commands

