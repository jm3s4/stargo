---
title: stargo
---

<!-- Generated automatically by stargo docs. Do not edit directly. -->

# NAME

stargo - Programmable, high-performance API runtime powered by Starlark and Go.

# SYNOPSIS

stargo

**Usage**:

```
stargo [GLOBAL OPTIONS] [command [COMMAND OPTIONS]] [ARGUMENTS...]
```

# COMMANDS

## serve, s

Start the HTTP API server from an entrypoint manifest

**--config, -c**="": Path to entrypoint manifest or remote URI

**--host, -H**="": Host address to bind the listener (overrides stargo.toml)

**--log-format**="": Log output format (text, json) (default: "text")

**--log-level**="": Log level (debug, info, warn, error) (default: "info")

**--poll-interval**="": Polling interval for remote manifests (e.g. 30s, 5m)

**--port, -p**="": Port to bind the listener (overrides stargo.toml) (default: 0)

**--verbose, -v**: Enable debug logging (shorthand for --log-level=debug)

## build, b

Compile manifests, schemas, and configurations into a standalone binary

**--config, -c**="": Path to entrypoint manifest

**--output, -o**="": Output binary path (default: "server")

## test, t

Discover and execute Starlark unit test suites

**--config, -c**="": Path to entrypoint manifest

**--run, -r**="": Run only test functions matching the regular expression

**--timeout**="": Overall test execution timeout (e.g. 10m)

**--verbose, -v**: Enable verbose per-test reporting

## openapi, oas, spec

Export OpenAPI 3.2 specification for the compiled manifests

**--config, -c**="": Path to entrypoint manifest

**--format, -f**="": Output format (json, yaml) (default: "json")

**--output, -o**="": Write output to a file instead of stdout

## lint, check, validate

Validate manifest schemas, types, and referential integrity

**--config, -c**="": Path to entrypoint manifest

## routes

List all compiled endpoints, contracts, and security rules

**--config, -c**="": Path to entrypoint manifest

## mcp

Run Model Context Protocol (MCP) server over STDIO or inspect tools

**--config, -c**="": Path to entrypoint manifest

### list

List all registered MCP tools and their input schemas

## jobs, job

Inspect and execute scheduled background jobs

**--config, -c**="": Path to entrypoint manifest

### list, ls

List all registered background jobs, schedules, and locking policies

### run

Execute a background job immediately on-demand

**--config, -c**="": Path to entrypoint manifest

**--force**: Bypass distributed lock acquisition

**--timeout**="": Override declared job execution timeout (e.g. 30m)

## mod

Manage Starlark package dependencies and vendor directories

### get, add

Download and add a package dependency to stargo.toml and stargo.lock

### remove, rm

Remove a package dependency from stargo.toml and stargo.lock

### update

Update package dependencies to latest matching versions

### tidy

Prune unused dependencies and synchronize stargo.lock

### vendor

Copy all dependencies into a local ./vendor directory

## stub

Generate stargo.pyi Python type stubs for editor autocompletion

**--output, -o**="": Write output to a specific file instead of stdout

## version, v

Print version and build metadata

**--short, -s**: Print only the semantic version string
