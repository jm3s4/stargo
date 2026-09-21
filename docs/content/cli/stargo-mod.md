---
title: stargo mod
---

<!-- Generated automatically by stargo docs. Do not edit directly. -->

# NAME

mod - Manage Starlark package dependencies and vendor directories

# SYNOPSIS

mod

**Usage**:

```
mod [GLOBAL OPTIONS] [command [COMMAND OPTIONS]] [ARGUMENTS...]
```

# COMMANDS

## get, add

Download and add a package dependency to stargo.toml and stargo.lock

## remove, rm

Remove a package dependency from stargo.toml and stargo.lock

## update

Update package dependencies to latest matching versions

## tidy

Prune unused dependencies and synchronize stargo.lock

## vendor

Copy all dependencies into a local ./vendor directory
