## hostinger ai-router usage get

Get AI Router account usage

### Synopsis

Retrieve AI Router usage of your whole account over a trailing period: requests, errors, token counts,
average latency and credits charged (1 credit = $0.01). The response holds totals for the period and
hourly or daily buckets, each broken down per model.

Use this endpoint to track spending and traffic across all of your API keys.

```
hostinger ai-router usage get [flags]
```

### Examples

```
  hostinger ai-router usage get
```

### Options

```
  -h, --help[=true|false]   help for get
      --period 1h           Trailing time range ending now: 1h or `24h` (hourly buckets), `7d` or `30d` (daily buckets) (one of: 1h, 24h, 7d, 30d) (default "24h")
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

* [hostinger ai-router usage](hostinger_ai-router_usage.md)	 - Usage commands

