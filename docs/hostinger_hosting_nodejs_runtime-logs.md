## hostinger hosting nodejs runtime-logs

Get Node.js runtime logs

### Synopsis

Returns the Node.js application's runtime console log entries, oldest first, each with
timestamp, level and message. On the first call optionally send `period` (`1h`, `3h`, `6h`,
`12h`, `1d`, `1w` or `1m`; the last day is returned when it is omitted), `levels` and `limit`
(1-5000, default 1000); when more entries match than `limit`, the newest are kept.

To poll for new entries send `total_lines + 1` from the previous response as `from_line`
and omit `period`; `period` and `from_line` cannot be combined. Lines that are not JSON
with a timestamp, level and message are skipped, so `logs` may hold fewer than `limit`
entries while `total_lines` counts every raw line. Entries with a timestamp before
`last_deployed_at` belong to the previous deployment. Returns an empty `logs` list when
the application has not written a log file yet.

The website can be given as [domain] (the account username is looked up), as <username> <domain>, or left out, in which case it comes from --domain, HOSTINGER_DOMAIN, the .hostinger/site.json written by `hostinger up` or `hostinger link`, the default_domain in the config file, or a prompt when run in a terminal.

```
hostinger hosting nodejs runtime-logs [domain] [flags]
```

### Examples

```
  hostinger hosting nodejs runtime-logs mydomain.tld
```

### Options

```
      --from-line total_lines + 1   1-based line of the log file to start from. For polling send total_lines + 1 from the previous response. Cannot be combined with `period`.
  -h, --help[=true|false]           help for runtime-logs
      --levels strings              Return only entries with these log levels, sent as a comma-separated list, e.g. ERROR,WARN. Level names are case-insensitive. Matching runs on the raw log line, so entries written with numeric levels (for example by pino) are excluded while this filter is set. (one of: LOG, ERROR, WARN, INFO, DEBUG, TRACE)
      --limit int                   Maximum number of log entries to return. When more entries match, the newest are kept. (default 1000)
      --period 1h                   Time window for the first fetch: 1h, `3h`, `6h`, `12h`, `1d`, `1w` or `1m`. Optional: when neither `period` nor `from_line` is sent, `1d` is used. Cannot be combined with `from_line`. (one of: 1h, 3h, 6h, 12h, 1d, 1w, 1m)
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

* [hostinger hosting nodejs](hostinger_hosting_nodejs.md)	 - NodeJS commands

