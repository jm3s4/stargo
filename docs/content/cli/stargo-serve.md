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
[--port|-p]=[value]
[--project-root|-r|--root]=[value]
[--verbose|-v]
```

**Usage**:

```
serve [GLOBAL OPTIONS] [command [COMMAND OPTIONS]] [ARGUMENTS...]
```

# GLOBAL OPTIONS

**--config, -c**="": Path to entrypoint manifest or remote URI

**--host, -H**="": Host address to bind the listener

**--log-format**="": Log output format (text, json)

**--log-level**="": Log level (debug, info, warn, error)

**--port, -p**="": Port to bind the listener (default: 0)

**--project-root, -r, --root**="": Root directory for workspace imports (defaults to manifest directory)

**--verbose, -v**: Enable debug logging (shorthand for --log-level=debug)
