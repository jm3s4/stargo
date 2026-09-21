---
title: stargo serve
---

<!-- Generated automatically by stargo docs. Do not edit directly. -->

# NAME

serve - Start the HTTP API server from an entrypoint manifest

# SYNOPSIS

serve

```
[--config|-c]=[value]
[--host|-H]=[value]
[--log-format]=[value]
[--log-level]=[value]
[--poll-interval]=[value]
[--port|-p]=[value]
[--verbose|-v]
```

**Usage**:

```
serve [GLOBAL OPTIONS] [command [COMMAND OPTIONS]] [ARGUMENTS...]
```

# GLOBAL OPTIONS

**--config, -c**="": Path to entrypoint manifest or remote URI

**--host, -H**="": Host address to bind the listener (overrides stargo.toml)

**--log-format**="": Log output format (text, json) (default: "text")

**--log-level**="": Log level (debug, info, warn, error) (default: "info")

**--poll-interval**="": Polling interval for remote manifests (e.g. 30s, 5m)

**--port, -p**="": Port to bind the listener (overrides stargo.toml) (default: 0)

**--verbose, -v**: Enable debug logging (shorthand for --log-level=debug)
