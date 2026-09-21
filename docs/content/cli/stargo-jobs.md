---
title: stargo jobs
---

<!-- Generated automatically by stargo docs. Do not edit directly. -->

# NAME

jobs - Inspect and execute scheduled background jobs

# SYNOPSIS

jobs

```
[--config|-c]=[value]
```

**Usage**:

```
jobs [GLOBAL OPTIONS] [command [COMMAND OPTIONS]] [ARGUMENTS...]
```

# GLOBAL OPTIONS

**--config, -c**="": Path to entrypoint manifest

# COMMANDS

## list, ls

List all registered background jobs, schedules, and locking policies

## run

Execute a background job immediately on-demand

**--config, -c**="": Path to entrypoint manifest

**--force**: Bypass distributed lock acquisition

**--timeout**="": Override declared job execution timeout (e.g. 30m)
