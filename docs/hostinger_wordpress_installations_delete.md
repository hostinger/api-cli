## hostinger wordpress installations delete

Delete WordPress installation

### Synopsis

Delete the specified WordPress installation, with optional file and database
removal. This removes all associated components including plugins, themes,
staging websites and any other related data.

Provide the WordPress installation (software) identifier in the path. It can
be obtained from GET /api/hosting/v1/wordpress/installations (the `id` field).

This operation is asynchronous: the 202 response means the deletion is queued, not
finished, and returns a `job_id`. Poll GET /api/hosting/v1/jobs/{job_id} every few
seconds until `status` is `succeeded`, or `failed` with the reason in
`error.message`.

Returns 409 with a `job_id` while a deletion of the same installation is already
queued or running. Poll that job until it finishes, then retry the request.

The deletion job fails if another change to the installation, such as a core
update, is still running. Wait for that job to finish, then retry the deletion.

The hosting account can be given as [username] or left out, in which case it comes from --username, HOSTINGER_USERNAME, the website named by --domain or HOSTINGER_DOMAIN, the .hostinger/site.json written by `hostinger up` or `hostinger link`, default_domain in the config file, or a prompt when run in a terminal.

```
hostinger wordpress installations delete [username] <software> [flags]
```

### Examples

```
  hostinger wordpress installations delete u123456789 1232456789
```

### Options

```
      --delete-database[=true|false]   Delete the installation database.
      --delete-files[=true|false]      Delete installation files from disk.
  -h, --help[=true|false]              help for delete
  -y, --yes[=true|false]               Skip the confirmation prompt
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

* [hostinger wordpress installations](hostinger_wordpress_installations.md)	 - Installations commands

