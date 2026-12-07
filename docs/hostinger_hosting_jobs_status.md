## hostinger hosting jobs status

Get job status

### Synopsis

Get the status of a queued operation by its `job_id`. An endpoint that queues an
operation, such as `Update WordPress core` or `Toggle maintenance mode`, returns the
`job_id` in its 202 response, or in its 409 response when the same operation is already
queued or running.

`status` moves from `queued` to `running`, then ends as `succeeded` or `failed`. Poll
every few seconds until it is `succeeded` or `failed`. A `failed` job carries the reason
in `error.message`.

The status stays available for a limited time after the operation finishes. After that,
and for an unknown job ID, the endpoint returns 404.

```
hostinger hosting jobs status <job_id> [flags]
```

### Examples

```
  hostinger hosting jobs status 01920f3e-7c4b-7a1e-9f3d-2b6c8e4a1d57
```

### Options

```
  -h, --help[=true|false]   help for status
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

* [hostinger hosting jobs](hostinger_hosting_jobs.md)	 - Jobs commands

