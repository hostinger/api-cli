## hostinger hosting git

Git commands

```
hostinger hosting git [flags]
```

### Options

```
  -h, --help[=true|false]   help for git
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

* [hostinger hosting](hostinger_hosting.md)	 - Hosting commands
* [hostinger hosting git auto-deployment-logs](hostinger_hosting_git_auto-deployment-logs.md)	 - Get Git auto-deployment logs
* [hostinger hosting git auto-deployment-settings](hostinger_hosting_git_auto-deployment-settings.md)	 - Get Git auto-deployment settings
* [hostinger hosting git delete-auto-deployment-settings](hostinger_hosting_git_delete-auto-deployment-settings.md)	 - Delete Git auto-deployment settings
* [hostinger hosting git deploy-website-repository](hostinger_hosting_git_deploy-website-repository.md)	 - Deploy website Git repository
* [hostinger hosting git generate-ssh-key](hostinger_hosting_git_generate-ssh-key.md)	 - Generate Git SSH key
* [hostinger hosting git list-auto-deployments](hostinger_hosting_git_list-auto-deployments.md)	 - List Git auto-deployments
* [hostinger hosting git list-installation-repositories](hostinger_hosting_git_list-installation-repositories.md)	 - List Git installation repositories
* [hostinger hosting git list-installations](hostinger_hosting_git_list-installations.md)	 - List Git installations
* [hostinger hosting git list-website-repositories](hostinger_hosting_git_list-website-repositories.md)	 - List website Git repositories
* [hostinger hosting git ssh-public-key](hostinger_hosting_git_ssh-public-key.md)	 - Get Git SSH public key
* [hostinger hosting git update-auto-deployment-settings](hostinger_hosting_git_update-auto-deployment-settings.md)	 - Update Git auto-deployment settings

