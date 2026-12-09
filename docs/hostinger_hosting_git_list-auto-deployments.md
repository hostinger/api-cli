## hostinger hosting git list-auto-deployments

List Git auto-deployments

### Synopsis

Lists the Git auto-deployments of the website, newest first. Saving the auto-deployment
settings with `is_enabled` true starts one, and so does every push to the configured branch.
A deployment is listed once it starts, which can take a few minutes.

`state` is `deploying`, then `completed` or `failed` with `error_message`;
`Get Git auto-deployment logs` returns its log. Match a push by `details.commit.hash`. A
deployment started by saving the settings has no commit: match it by `created_at`.

Node.js websites, including headless ones with build settings, and Website Builder websites
get no auto-deployments. On Node.js a push starts a build instead: see `List NodeJS builds`.

The website can be given as [domain] (the account username is looked up), as <username> <domain>, or left out, in which case it comes from --domain, HOSTINGER_DOMAIN, the .hostinger/site.json written by `hostinger up` or `hostinger link`, the default_domain in the config file, or a prompt when run in a terminal.

```
hostinger hosting git list-auto-deployments [domain] [flags]
```

### Examples

```
  hostinger hosting git list-auto-deployments mydomain.tld
```

### Options

```
      --all[=true|false]    Fetch every page and print all items
  -h, --help[=true|false]   help for list-auto-deployments
      --page int            Page number
      --per-page int        Number of items per page (default 25)
      --states strings      Only deployments in these states. Accepts a comma-separated list. (one of: deploying, completed, failed)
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

