## hostinger managed-apps applications

Applications commands

```
hostinger managed-apps applications [flags]
```

### Options

```
  -h, --help[=true|false]   help for applications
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

* [hostinger managed-apps](hostinger_managed-apps.md)	 - Managed Apps commands
* [hostinger managed-apps applications containers](hostinger_managed-apps_applications_containers.md)	 - Get application containers
* [hostinger managed-apps applications delete](hostinger_managed-apps_applications_delete.md)	 - Delete application
* [hostinger managed-apps applications deploy](hostinger_managed-apps_applications_deploy.md)	 - Deploy application
* [hostinger managed-apps applications list](hostinger_managed-apps_applications_list.md)	 - List applications
* [hostinger managed-apps applications logs](hostinger_managed-apps_applications_logs.md)	 - Get application logs
* [hostinger managed-apps applications restart](hostinger_managed-apps_applications_restart.md)	 - Restart application
* [hostinger managed-apps applications run-action](hostinger_managed-apps_applications_run-action.md)	 - Run application action
* [hostinger managed-apps applications save-settings](hostinger_managed-apps_applications_save-settings.md)	 - Save application settings
* [hostinger managed-apps applications settings](hostinger_managed-apps_applications_settings.md)	 - Get application settings
* [hostinger managed-apps applications start](hostinger_managed-apps_applications_start.md)	 - Start application
* [hostinger managed-apps applications stop](hostinger_managed-apps_applications_stop.md)	 - Stop application
* [hostinger managed-apps applications update](hostinger_managed-apps_applications_update.md)	 - Update application

