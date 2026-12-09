## hostinger vps docker create

Create new project

### Synopsis

Deploy new project from docker-compose.yaml contents or download contents from URL.

URL can be Github repository url in format https://github.com/[user]/[repo]
and it will be automatically resolved to docker-compose.yaml file in
master branch. Any other URL provided must return docker-compose.yaml
file contents.

If project with the same name already exists, existing project will be replaced.

Images must be prebuilt: services with a `build` section are not supported and fail to deploy.
Use `image` instead.

This operation is asynchronous and returns an action. A `success` action does not yet guarantee
that the containers are running: after the action finishes, check the project with the
`Get project containers` endpoint. An empty container list means the deploy failed.

```
hostinger vps docker create <virtual-machine-id> [flags]
```

### Examples

```
  hostinger vps docker create 1268054 --content value --project-name my-project-1
```

### Options

```
      --content string          URL pointing to docker-compose.yaml file, Github repository or raw YAML content of the compose file
      --environment string      Project environment variables
  -h, --help[=true|false]       help for create
      --project-name string     Docker Compose project name using alphanumeric characters, dashes, and underscores only
      --wait[=true|false]       Wait until the action finishes
      --wait-timeout duration   Maximum time to wait with --wait (default 10m0s)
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

* [hostinger vps docker](hostinger_vps_docker.md)	 - Docker Manager commands

