## hostinger managed-apps applications deploy

Deploy application

### Synopsis

Deploy a catalog app on a Managed apps virtual machine that has no app,
or redeploy the installed app with a new .env.
A virtual machine runs one app, so do not deploy a different app next to the installed one:
to switch apps, change the virtual machine's app instead.
A redeploy keeps the docker-compose.yaml on the virtual machine. Settings the catalog generates
get a new value when left out, so send the full current .env on a redeploy. A hidden secret line sent
back exactly as Get application settings returned it keeps its current value on a redeploy and is
refused on a new install.

Follow the returned action ID until it reaches `success` or `error`.

```
hostinger managed-apps applications deploy <virtual-machine-id> <catalog-application-id> [flags]
```

### Examples

```
  hostinger managed-apps applications deploy 0f9c1d2e-7b4a-4c3d-9e8f-1a2b3c4d5e6f 6
```

### Options

```
      --environment string      .env of the app, one KEY=value per line. A setting the catalog generates, such as an access key or the time zone, gets a value when it is left out; a required setting without a value is refused. For n8n, N8N_INSTANCE_OWNER_EMAIL and N8N_INSTANCE_OWNER_PASSWORD set the owner account: the password is stored only as a hash, and both settings are removed once the app runs
  -h, --help[=true|false]       help for deploy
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

