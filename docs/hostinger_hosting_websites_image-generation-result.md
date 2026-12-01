## hostinger hosting websites image-generation-result

Get website image generation result

### Synopsis

Get the state and result of an AI image generation started for a website of the hosting
account with
POST /api/hosting/v1/accounts/{username}/websites/{domain}/content/images/generate.
It works for any website of the account, with or without WordPress.

While the generation is still running only `status: in-progress` is returned and `result`
is `null`; poll every few seconds. Once `completed`, `result` holds temporary image URLs
together with the time they expire, so download the images before then. Each image comes
with its real `width` and `height`; only a logo's differ from the requested size. A `failed`
generation has no `result`; start a new one. Unknown or expired generation IDs return
404: a result is kept for about 10 minutes after the generation finishes. Polling is not
subject to the 10 requests per minute limit of starting a generation.

Use the same hosting account username and website domain the generation was started
with.

The website can be given as [domain] (the account username is looked up), as <username> <domain>, or left out, in which case it comes from --domain, HOSTINGER_DOMAIN, the .hostinger/site.json written by `hostinger up` or `hostinger link`, the default_domain in the config file, or a prompt when run in a terminal.

```
hostinger hosting websites image-generation-result [domain] <generation_id> [flags]
```

### Examples

```
  hostinger hosting websites image-generation-result mydomain.tld 9d4f8a1e-2b3c-4d5e-8f6a-7b8c9d0e1f2a
```

### Options

```
  -h, --help[=true|false]   help for image-generation-result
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

* [hostinger hosting websites](hostinger_hosting_websites.md)	 - Websites commands

