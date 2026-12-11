## hostinger managed-apps applications save-settings

Save application settings

### Synopsis

Save an installed app's docker-compose.yaml, .env or both, and redeploy the app with them.
Read both with Get application settings first and send each file whole, with hidden secret lines
exactly as returned.
The virtual machine must be running.

All containers are recreated, so the app is down for a few seconds; data volumes keep their data.
Follow the returned action ID until it reaches `success` or `error`: on `error` the files are
saved but the deploy failed, and the app's logs say why.

```
hostinger managed-apps applications save-settings <virtual-machine-id> <project-name> [flags]
```

### Examples

```
  hostinger managed-apps applications save-settings 0f9c1d2e-7b4a-4c3d-9e8f-1a2b3c4d5e6f openclaw-x7k2
```

### Options

```
      --content "8080:3000"     The whole docker-compose.yaml. It must parse as YAML, and the first published port must give its container port as a number ("8080:3000"); that service gets public port 80
      --environment string      The whole .env, one KEY=value per line, written as sent: keys left out are removed. A hidden secret line sent back exactly as Get application settings returned it keeps its current value
  -h, --help[=true|false]       help for save-settings
      --wait[=true|false]       Wait until the action finishes
      --wait-timeout duration   Maximum time to wait with --wait (default 10m0s)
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

