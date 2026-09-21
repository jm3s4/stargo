---
title: stargo jobs run
---

<!-- Generated automatically by stargo docs. Do not edit directly. -->

# NAME

run - Execute a background job immediately on-demand

# SYNOPSIS

run

```
[--config|-c]=[value]
[--force]
[--timeout]=[value]
```

**Usage**:

```
run [GLOBAL OPTIONS] [command [COMMAND OPTIONS]] [ARGUMENTS...]
```

# GLOBAL OPTIONS

**--config, -c**="": Path to entrypoint manifest

**--force**: Bypass distributed lock acquisition

**--timeout**="": Override declared job execution timeout (e.g. 30m)
