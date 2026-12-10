## hostinger managed-apps firewalls add-rule

Add firewall rule

### Synopsis

Add an allow rule to a firewall of a Managed apps virtual machine, up to 100 rules. On an enabled firewall the
rule is not applied until you sync the firewalls.

Returns the firewall with its rules.

```
hostinger managed-apps firewalls add-rule <virtual-machine-id> <firewall-id> [flags]
```

### Examples

```
  hostinger managed-apps firewalls add-rule 0f9c1d2e-7b4a-4c3d-9e8f-1a2b3c4d5e6f 3 --protocol TCP --source custom
```

### Options

```
  -h, --help[=true|false]      help for add-rule
      --port any               any, a port (`22`) or a range (`1000:2000`). Required for TCP and UDP; for SSH, HTTP, HTTPS, MySQL and PostgreSQL leave it out or send their port; for other protocols leave it out or send `any`
      --protocol string        SSH, HTTP, HTTPS, MySQL and PostgreSQL are stored by name with their port and applied as TCP (one of: TCP, UDP, ICMP, ICMPv6, GRE, ESP, AH, any, SSH, HTTP, HTTPS, MySQL, PostgreSQL)
      --source string          (one of: any, custom)
      --source-detail source   IPv4 or IPv6 address or CIDR, required when source is `custom`; ICMP takes IPv4 only, ICMPv6 IPv6 only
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

* [hostinger managed-apps firewalls](hostinger_managed-apps_firewalls.md)	 - Firewalls commands

