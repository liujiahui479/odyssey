# Odysseus

## What is Odysseus?

Odysseus is an RPC server that provides an API to deliver zhi+ advertisements to zhi+ client. It is written in Go and
base on [gRPC](https://grpc.io/) framework.

## Why Odysseus?

## How to use?

### Build

```bash
make build
```

### Run

Usage:

```bash
Odyssus is a gRPC server to serve zplus outside requests.

Usage:
  odysseus [flags]
  odysseus [command]

Available Commands:
  completion  Generate the autocompletion script for the specified shell
  help        Help about any command
  version     Print version

Flags:
  -c, --config stringArray     Config file path or Apollo key. Support format: json, toml, yaml, yml, properties, props, prop, hcl, tfvars, dotenv, env, ini. (default [config/odysseus.yaml])
      --config-source string   Config source. Options: file, apollo (default "file")
  -h, --help                   help for odysseus

Use "odysseus [command] --help" for more information about a command.
```

Example: run with local config files

```bash
./bin/odysseus -c config/odysseus-prod.yaml -c config/odysseus-ccs.yaml
```

Example: run with Apollo configs

```bash
./bin/odysseus --config-source apollo -c odysseus_config -c odysseus_ccs
```
