## hostinger gpu instances create-llm

Create LLM instance

### Synopsis

Create a new GPU instance with a preinstalled LLM.

Pick `llm_model_variant_id` from the LLM model variant list and `pool_group_id` from the `pool_groups` of
that variant. The instance runs on the cheapest available instance type in the group. Your account must
have enough credits to run the instance for its first hour.

The instance is created asynchronously: a successful request returns immediately, and the instance
appears in the instance list while its `status` moves from `created` through `creating` to `running`.

The model is installed after the instance reaches `running`; the instance is ready once its `action_lock`
is `unlocked`. The services of the model are exposed automatically on randomly assigned public ports, so
get their `hostname` and `external_port` from the exposed services list. If the service is Open WebUI,
sign up right away: the first account created on it becomes the administrator.

Use this endpoint to deploy a ready-to-use LLM on a GPU.

```
hostinger gpu instances create-llm [flags]
```

### Examples

```
  hostinger gpu instances create-llm --llm-model-variant-id 42 --name my-llm-1 --pool-group-id 232
```

### Options

```
  -h, --help[=true|false]           help for create-llm
      --llm-model-variant-id int    LLM model variant ID from the LLM model variant list
      --name string                 Instance name, unique among your instances. Letters, numbers, dashes and underscores only
      --pool-group-id pool_groups   GPU pool group ID from the pool_groups of the selected variant
      --public-keys strings         SSH public keys to add to the instance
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

* [hostinger gpu instances](hostinger_gpu_instances.md)	 - Instances commands

