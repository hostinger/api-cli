## hostinger managed-apps virtual-machines setup

Setup virtual machine

### Synopsis

Set up a new Managed apps virtual machine, one that is waiting for setup, in a data center. With a catalog
app, the app is deployed once the virtual machine is running, settings the catalog generates are filled in,
and the time zone comes from the data center.

Leave `catalog_application_id` out to get a virtual machine running Debian 13 with Docker and no app, to use
over SSH; `environment` is refused without it. A catalog app can be deployed onto it later.

Returns the create action. Follow it with its ID until it reaches `success` or `error`; when an app is
given, the app deploy runs as a second action after it, listed in the virtual machine's actions.

```
hostinger managed-apps virtual-machines setup <virtual-machine-id> [flags]
```

### Examples

```
  hostinger managed-apps virtual-machines setup 0f9c1d2e-7b4a-4c3d-9e8f-1a2b3c4d5e6f --data-center-id 11
```

### Options

```
      --catalog-application-id int   Catalog app to deploy once the virtual machine is running. Leave it out for a virtual machine running Debian 13 with Docker and no app; a catalog app can be deployed onto it later
      --data-center-id int           Data center to create the virtual machine in
      --environment string           .env of the app, one KEY=value per line. A setting the catalog generates, such as an access key or the time zone, gets a value when it is left out; a required setting without a value, or a hidden secret copied from Get application settings, is refused. For n8n, N8N_INSTANCE_OWNER_EMAIL and N8N_INSTANCE_OWNER_PASSWORD create the owner account: the password is stored only as a hash, and both settings are removed once the app runs. Only with catalog_application_id
  -h, --help[=true|false]            help for setup
      --wait[=true|false]            Wait until the action finishes
      --wait-timeout duration        Maximum time to wait with --wait (default 10m0s)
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

