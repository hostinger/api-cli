## hostinger

Hostinger API Command Line Interface

### Synopsis

Hostinger API Command Line Interface.

Get started:
  1. Sign in:        hostinger auth login   (or: hostinger config set api_token, or set HOSTINGER_API_TOKEN)
  2. Try a command:  hostinger agency-hosting domains list

Output is a table on a terminal and JSON when piped; pick one with --format
(table|json|yaml|tree) or filter it with --jq. Missing arguments and required
flags are prompted for in a terminal (disable with --no-input). Commands that
delete, stop, buy, send or hand over access ask for confirmation (skip with
--yes, which every command accepts), and --dry-run prints the request as curl
without sending it.

If the CLI or the API is broken, slow, odd or missing something you need,
report it with "hostinger feedback" (see its --help). Once signed in, AI agents
can do so without asking first: a report goes to Hostinger and changes nothing
in the account.

Documentation: https://github.com/hostinger/api-cli/tree/main/docs

### Options

```
      --config string           Config file (default is $HOME/.hostinger.yaml)
      --domain string           Website domain for commands that act on a website (default: HOSTINGER_DOMAIN, .hostinger/site.json, or default_domain in the config)
      --dry-run[=true|false]    Print the request as a curl command instead of sending it
  -o, --format string           Output format: table|json|yaml|tree (default: table on a terminal, json when piped)
  -h, --help[=true|false]       help for hostinger
      --jq string               Filter the JSON response with a jq expression, e.g. '.data[].id'
      --no-input[=true|false]   Never prompt; fail when an argument, flag or confirmation is missing
      --order-id string         Order for commands that act on an order (default: HOSTINGER_ORDER_ID, .hostinger/site.json for hosting, or a prompt)
      --username string         Hosting account for commands that act on an account (default: HOSTINGER_USERNAME, the website from --domain, or .hostinger/site.json)
      --verbose[=true|false]    Print the config file used and each HTTP request to stderr
```

### SEE ALSO

* [hostinger agency-hosting](hostinger_agency-hosting.md)	 - Agency Hosting commands
* [hostinger agent-readiness](hostinger_agent-readiness.md)	 - Agent Readiness commands
* [hostinger ai-router](hostinger_ai-router.md)	 - AI Router commands
* [hostinger auth](hostinger_auth.md)	 - Sign in and check which credentials are used
* [hostinger billing](hostinger_billing.md)	 - Billing commands
* [hostinger completion](hostinger_completion.md)	 - Generate the autocompletion script for the specified shell
* [hostinger config](hostinger_config.md)	 - Read and write CLI settings
* [hostinger dns](hostinger_dns.md)	 - DNS commands
* [hostinger domains](hostinger_domains.md)	 - Domains commands
* [hostinger ecommerce](hostinger_ecommerce.md)	 - Ecommerce commands
* [hostinger feedback](hostinger_feedback.md)	 - Tell Hostinger what is broken, slow, missing or good
* [hostinger gpu](hostinger_gpu.md)	 - GPU commands
* [hostinger horizons](hostinger_horizons.md)	 - Horizons commands
* [hostinger hosting](hostinger_hosting.md)	 - Hosting commands
* [hostinger link](hostinger_link.md)	 - Link this directory to a website
* [hostinger mail](hostinger_mail.md)	 - Mail commands
* [hostinger managed-apps](hostinger_managed-apps.md)	 - Managed Apps commands
* [hostinger preview](hostinger_preview.md)	 - Share a local dev server at a temporary public URL
* [hostinger reach](hostinger_reach.md)	 - Reach commands
* [hostinger unlink](hostinger_unlink.md)	 - Forget the website this directory is linked to
* [hostinger up](hostinger_up.md)	 - Deploy a directory
* [hostinger version](hostinger_version.md)	 - Show the current version
* [hostinger vps](hostinger_vps.md)	 - VPS commands
* [hostinger wordpress](hostinger_wordpress.md)	 - WordPress commands

