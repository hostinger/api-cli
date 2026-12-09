## hostinger managed-apps applications run-action

Run application action

### Synopsis

Run one action inside an installed app and get the app's answer, within about 45 seconds.

- OpenClaw: `gateway.status`, `gateway.restart`, `channels.{telegram|whatsapp}.status`,
  `channels.{telegram|whatsapp}.settings.get`, `channels.{telegram|whatsapp}.settings.update`,
  `channels.{telegram|whatsapp}.disconnect`, `channels.telegram.pairing.list`,
  `channels.telegram.pairing.approve` (`params.code`) and `channels.whatsapp.pairing.{start|poll|cancel}`.
- Hermes: `gateway.status` and `channels.telegram.{status|settings.get|settings.update|disconnect}`.
- OpenClaw and Hermes: `models.auth.openai.{start|status|cancel|logout}`, the ChatGPT sign-in.
- n8n: `gateway.status` and `owner.reset` (`params.email`, `params.password`: the owner's new sign-in;
  the app is redeployed with it).
- Paperclip: `gateway.status`.

`gateway.status` answers `offline` instead of an error when the virtual machine or the app is not running;
other actions need a running virtual machine. A change waits up to 5 seconds for another change to the
same app to finish.

JSON flags take inline JSON, @file.json, or - to read stdin. Example values:

  --params
    {}

```
hostinger managed-apps applications run-action <virtual-machine-id> <project-name> <application-action> [flags]
```

### Examples

```
  hostinger managed-apps applications run-action 0f9c1d2e-7b4a-4c3d-9e8f-1a2b3c4d5e6f openclaw-x7k2 gateway.status
```

### Options

```
  -h, --help[=true|false]   help for run-action
      --params code         Action parameters, such as code for `channels.telegram.pairing.approve`; checked per action, unknown keys are dropped (JSON, @file or -; shape in the help above)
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

* [hostinger managed-apps applications](hostinger_managed-apps_applications.md)	 - Applications commands

