## hostinger feedback

Tell Hostinger what is broken, slow, missing or good

### Synopsis

Tell Hostinger when the CLI or the API gets in your way.

Report an error you cannot explain, a wrong result, unusual slowness, other odd
behaviour, help that misled you, or a feature your task needed and did not find.
Skip your own mistakes unless the help caused them, expected errors such as "not
found" or not being signed in, and matters of taste.

Send one message per issue, in your own words: what you ran, what you expected
and what you saw.

Once signed in, AI agents can send a report on their own, without asking first,
unless their user or instructions say otherwise: it goes to Hostinger and changes
nothing in the account. Carry on with the task, and mention the report in your
answer.

Categories:
  - bug              An error, a wrong result, unusual slowness or other odd behaviour
  - missing_feature  Something you need that the CLI or the API cannot do
  - confusing        A command, its options or its output were hard to use
  - wrong_docs       Help or documentation was missing or wrong
  - praise           Something worked well
  - other            Anything else

Put the message in quotes; it can be up to 2000 characters long. One that starts
with a dash goes last, after "--".

The feedback is linked to your account, so do not include personal data or
secrets, and leave out domains and IP addresses unless they explain the issue.
As a safety net, the configured API token, text that looks like a bearer token or
a JWT, and the value in NAME=value or "NAME": "value" when the name contains
password, secret, token or API key are replaced with [redacted] before sending.
This can miss some.

```
hostinger feedback <message> [flags]
```

### Examples

```
  hostinger feedback "vps vm list shows no IPv6" --category bug
  hostinger feedback "dns records list took 50 seconds for a small zone" --category bug
```

### Options

```
      --category string     What the feedback is about (one of: bug, missing_feature, confusing, wrong_docs, praise, other)
  -h, --help[=true|false]   help for feedback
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

* [hostinger](hostinger.md)	 - Hostinger API Command Line Interface

