## hostinger hosting git update-auto-deployment-settings

Update Git auto-deployment settings

### Synopsis

Creates or replaces the Git auto-deployment settings of the website: repository, branch, the
directory under the document root to deploy into, and `is_enabled`. Send the full set;
`is_enabled` defaults to true and `directory` to the document root. `installation_uuid` must
be an installation from `List Git installations` that belongs to the same customer as the
website.

For PHP and static websites, saving with `is_enabled` true deploys the branch right away and
every later push to that branch deploys again. Follow each deployment with
`List Git auto-deployments`. For Node.js and Website Builder websites saving does not clone
anything. On a Node.js website start the first deploy with
`Start Node.js build` using `source_type` `git`; pushes then trigger new builds with the build
settings stored for the website.

WARNING: a PHP or static deploy deletes the files already in the target folder and cannot be
undone. Ask the user before connecting a repository to a website or folder that has content.
Such a save is also rejected with 422 until `overwrite` is true: send it only after the user
agreed.

The website can be given as [domain] (the account username is looked up), as <username> <domain>, or left out, in which case it comes from --domain, HOSTINGER_DOMAIN, the .hostinger/site.json written by `hostinger up` or `hostinger link`, the default_domain in the config file, or a prompt when run in a terminal.

```
hostinger hosting git update-auto-deployment-settings [domain] [flags]
```

### Examples

```
  hostinger hosting git update-auto-deployment-settings mydomain.tld --branch main --installation-uuid 018f5e2a-1234-7890-abcd-1234567890ab --owner octocat --repository my-site
```

### Options

```
      --branch string                              Branch to deploy
      --directory string                           Subdirectory under the website document root to deploy into. Empty, null or omitted means the document root.
  -h, --help[=true|false]                          help for update-auto-deployment-settings
      --installation-uuid List Git installations   Active Git installation from List Git installations
      --is-enabled[=true|false]                    Whether pushes to the branch deploy automatically (default true)
      --overwrite[=true|false]                     Whether the files already in the target folder may be deleted; this cannot be undone. A PHP or static deploy deletes everything in the target folder except .env, subdomain folders and paths matched by the `.gitignore` of the repository. When false (default), a save with `is_enabled` true is rejected with 422 when the target folder has files, unless the same repository and folder are already saved with `is_enabled` true; a folder with only `default.php` or hidden files counts as empty. Send true only after the user agreed to replace those files.
      --owner List Git installation repositories   Repository owner login, as returned by List Git installation repositories. GitLab group paths use slashes.
      --repository string                          Repository name without the .git suffix
      --source-directory string                    Folder of the repository to deploy instead of the whole repository. Empty or null deploys the repository root. When omitted, the current value is kept (the repository root for new settings). Not used for Node.js websites.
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

