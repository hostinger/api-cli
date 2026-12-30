## hostinger auth login

Sign in through the browser

### Synopsis

Sign in through the browser (OAuth). The tokens are stored locally and
refreshed automatically; most commands also sign in on first use when no API
token is configured.

The browser ends on a 127.0.0.1 page served by this command. When the browser
runs on another machine (SSH, a container, a cloud agent) that page does not
load: copy its full address and pass it to --callback-url, on the machine where
you ran auth login, within an hour.

```
hostinger auth login [flags]
```

### Options

```
      --callback-url string   Finish a sign-in with the 127.0.0.1 address the browser could not load
  -h, --help[=true|false]     help for login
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

* [hostinger auth](hostinger_auth.md)	 - Sign in and check which credentials are used

