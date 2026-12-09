## hostinger managed-apps applications logs

Get application logs

### Synopsis

Read the last 300 log lines of every container of an installed app, grouped by container and oldest first.
When the logs are too large, a container keeps only its most recent lines behind a truncation notice;
when Docker could not read them, an `[error]` item says why.
The virtual machine must be running.

Use this endpoint to find out why an app does not start or misbehaves.

```
hostinger managed-apps applications logs <virtual-machine-id> <project-name> [flags]
```

### Examples

```
  hostinger managed-apps applications logs 0f9c1d2e-7b4a-4c3d-9e8f-1a2b3c4d5e6f openclaw-x7k2
```

### Options

```
  -h, --help[=true|false]   help for logs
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

* [hostinger managed-apps applications](hostinger_managed-apps_applications.md)	 - Applications commands

