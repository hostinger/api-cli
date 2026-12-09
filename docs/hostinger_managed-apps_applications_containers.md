## hostinger managed-apps applications containers

Get application containers

### Synopsis

Read the state of every container of an installed app, such as `redis` restarting or the app `unhealthy`.
The main service decides whether the app is ready; other services never fail an app action.
The virtual machine must be running.

Use this endpoint to find which service keeps an app from working.

```
hostinger managed-apps applications containers <virtual-machine-id> <project-name> [flags]
```

### Examples

```
  hostinger managed-apps applications containers 0f9c1d2e-7b4a-4c3d-9e8f-1a2b3c4d5e6f openclaw-x7k2
```

### Options

```
  -h, --help[=true|false]   help for containers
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

