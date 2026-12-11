## hostinger managed-apps virtual-machines recreate-with-application

Recreate virtual machine with application

### Synopsis

Change the app of a Managed apps virtual machine: the virtual machine is wiped, booted again for the
catalog app and the app is deployed. The IP addresses and the domain stay; every file, app and the
snapshot on the virtual machine are removed and cannot be restored. Also works for the app it already runs.

Returns the recreate action. Follow it with its ID until it reaches `success` or `error`; the app deploy
runs as a second action after it, listed in the virtual machine's actions.

```
hostinger managed-apps virtual-machines recreate-with-application <virtual-machine-id> [flags]
```

### Examples

```
  hostinger managed-apps virtual-machines recreate-with-application 0f9c1d2e-7b4a-4c3d-9e8f-1a2b3c4d5e6f --catalog-application-id 6
```

### Options

```
      --catalog-application-id int   Catalog app to deploy on the recreated virtual machine; may be the app it already runs
      --environment string           .env of the app, one KEY=value per line. A setting the catalog generates, such as an access key or the time zone, gets a value when it is left out; a required setting without a value, or a hidden secret copied from Get application settings, is refused. For n8n, N8N_INSTANCE_OWNER_EMAIL and N8N_INSTANCE_OWNER_PASSWORD create the owner account: the password is stored only as a hash, and both settings are removed once the app runs
  -h, --help[=true|false]            help for recreate-with-application
      --wait[=true|false]            Wait until the action finishes
      --wait-timeout duration        Maximum time to wait with --wait (default 10m0s)
  -y, --yes[=true|false]             Skip the confirmation prompt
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

* [hostinger managed-apps virtual-machines](hostinger_managed-apps_virtual-machines.md)	 - Virtual machines commands

