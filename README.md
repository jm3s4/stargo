> [!IMPORTANT]
> This project is currently highly experimental and unstable. Don't use it yet for anything serious.

> [!IMPORTANT]
> This project follows Documentation-Driven development. Most of the core functionality is implemented, but there are a few features that are documented because of the planning phase, but haven't been implemented yet (coming soon). For example, MCP servers, Valkey, Git package manager, Lockfile solver, the standalone binary compiler (`stargo build`), remote source polling, and maybe a few more that I can't remember.

# stargo

[![Go Reference](https://img.shields.io/badge/Go_Reference-pkg.go.dev-007D9C?style=flat-square)](https://pkg.go.dev/github.com/ju4n97/stargo)
[![Release](https://img.shields.io/github/v/release/ju4n97/stargo?style=flat-square&label=Release)](https://github.com/ju4n97/stargo/releases/latest)
[![CI](https://img.shields.io/github/actions/workflow/status/ju4n97/stargo/ci.yaml?style=flat-square&label=CI)](https://github.com/ju4n97/stargo/actions/workflows/ci.yaml)

`stargo` is a lightweight, programmable API runtime powered by Starlark and Go.

Define HTTP endpoints, input validation contracts, relational SQL queries, streaming responses, and zero-drift OpenAPI 3.2 specifications in deterministic Python-syntax scripts without writing boilerplate backend routing code or managing container build pipelines.

[Documentation](https://ju4n97.github.io/stargo/) · [Quickstart](https://ju4n97.github.io/stargo/docs/getting-started/quickstart) · [Examples](./samples)

## Story

Imagine you need to expose several private MySQL, PostgreSQL, MSSQL databases sitting in isolated corporate networks behind NAT firewalls. You need to connect these systems to modern web applications and third-party webhooks over secure reverse tunnels like [fatedier/frp](https://github.com/fatedier/frp).

Building this with conventional tools is something like:

- Setting up 10 separate microservice repositories in Go, Node.js, Spring Boot, FastAPI, etc.
- Managing 10 separate CI/CD pipelines, Docker registries, and deployment scripts every time a customer asks for a single query change.
- Struggle to get approval from enterprise IT security teams to install Node.js, Python virtual environments, Kubernetes, or Docker on customer's on-prem VMs.
- Using auto-CRUD engines like PostgREST, only to find yourself tied to PostgreSQL and pushing more complex business logic into database functions or views.
- Using heavy platforms like Hasura that consume nearly 1GB of RAM just sitting idle and are designed around a GraphQL-centric API model

stargo was built to solve this exact operational bottleneck. Instead of writing and compiling individual services, you drop a single 25MB static binary onto the host, then define the endpoints, database connections, and validation schemas in plain `.star` files. When business logic changes, you just need to update the script. No need for compilation step, container rebuilds, or microservice sprawl.

> [!NOTE]
> The initial concept was using HashiCorp HCL manifests, but this idea was dropped in favor of a full rewrite in pure Starlark for more flexibility, extensibility and to avoid GC pressure due to cty.

## Example

```python
load("@std//route.star", "route")
load("@std//schema.star", "s")
load("@std//sql.star", "sql")
load("@std//env.star", "env")
load("@std//problem.star", "problem")

# Initialize pooled database connection (PostgreSQL, MySQL, SQLite, MSSQL)
db = sql.connect(
    driver = "postgres",
    url = env["DATABASE_URL"],
    max_open = env.int("DB_MAX_OPEN", default = 25),
)

# Define schema contracts (aligned with JSON Schema 2020-12 and OpenAPI 3.2)
User = s.object("User", {
    "id": s.int(),
    "email": s.string(format = "email"),
    "role": s.string(enum = ["admin", "member"], default = "member"),
}, required = ["id", "email"])

# Procedural route handlers with native :named SQL bindings
def get_user(ctx):
    # Path parameter ctx.path["id"] is pre-coerced to a typed int64
    user = db.query_one("SELECT id, email, role FROM users WHERE id = :id", id = ctx.path["id"])
    if not user:
        return problem.new(404, "User not found")
    return 200, user

route.get(
    "/users/{id}",
    summary = "Retrieve user by ID",
    input = {"path": {"id": s.int(min = 1)}},
    output = {200: User},
    handler = get_user,
)
```

Run the server:

```bash
stargo serve main.star
```

Inspect the compiled routes:

```bash
stargo routes main.star
```

Export the verified OpenAPI 3.2 specification:

```bash
stargo openapi main.star --format yaml
```

## Core capabilities

- Multi-dialect relational SQL: Connect to [PostgreSQL, SQL Server, MySQL, and SQLite](https://ju4n97.github.io/stargo/stdlib/sql) with automatic `:named` parameter translation (`$1`, `@p1`, `?`).
- Atomic transactions: Wrap multi-step mutations in [`db.tx()`](https://ju4n97.github.io/stargo/stdlib/sql) with automatic rollback on unhandled errors or RFC 9457 Problem Details returns.
- Contract-driven Validation: Declare ingress validation rules across [path, query, header, and body](https://ju4n97.github.io/stargo/docs/concepts/contracts) coordinates using [`@std//schema`](https://ju4n97.github.io/stargo/stdlib/schema). Invalid requests halt with localized HTTP 422 errors.
- Egress response masking: Automatically strip undeclared database columns (such as password hashes or internal tenant IDs) from outgoing payloads before JSON serialization.
- Zero-drift OpenAPI 3.2: Endpoints compile directly into an in-memory [OpenAPI 3.2 specification](https://ju4n97.github.io/stargo/openapi/overview) with SHA-256 ETag caching.
- Interactive documentation portals: Mount embedded [Scalar, Swagger UI, Redoc, or Stoplight Elements](https://ju4n97.github.io/stargo/openapi/renderers) viewers without external asset dependencies.
- Socket streaming: Pipe data directly over [Server-Sent Events (SSE)](https://ju4n97.github.io/stargo/stdlib/stream) with keep-alive heartbeats or stream database cursors over newline-delimited JSON (NDJSON).
- Internationalization: Built-in [internationalization](https://ju4n97.github.io/stargo/docs/configuration/i18n) resolving RFC 9110 `Accept-Language` headers against embedded translation bundles.

## Go integration

In case you outgrow the core capabilities, stargo is also distributed as an embeddable Go library implementing `net/http.Handler`:

```go
package main

import (
    "log"
    "net/http"

    "github.com/ju4n97/stargo"
)

func main() {
    // Compile the Starlark application at startup
    app, err := stargo.New("main.star",
        stargo.WithConfigFile("stargo.toml"),
    )
    if err != nil {
        log.Fatalf("failed to compile stargo app: %v", err)
    }
    defer app.Close()

    // Mount StarGo inside a standard Go ServeMux
    mux := http.NewServeMux()
    mux.Handle("/api/", http.StripPrefix("/api", app))

    log.Println("Listening on :8080")
    log.Fatal(http.ListenAndServe(":8080", mux))
}
```

Custom Go plugins can be exposed to Starlark via `stargo.WithNativeModule`. See the [Go embedding guide](https://ju4n97.github.io/stargo/docs/extensibility/go-engine) for details.

## Editor autocompletion

Starlark shares Python 3 syntax rules. Editors provide autocompletion, hover signatures, and diagnostics using standard Python tools like Pylance, Pyright, PyCharm without custom LSP daemons.

Generate the type stub in your project root:

```bash
stargo stub > stargo.pyi
```

See the [IDE setup guide](https://ju4n97.github.io/stargo/docs/getting-started/ide-setup) for editor configurations.

## Installation

Install the standalone CLI daemon via `go install`:

```bash
go install github.com/ju4n97/stargo/cmd/stargo@latest
```

Precompiled binaries for Linux, macOS, and Windows, as well as container images, are documented in the [installation guide](https://ju4n97.github.io/stargo/docs/getting-started/installation).

## Examples

Find different examples in the [samples](samples) directory.

## Contributing

[CONTRIBUTING.md](CONTRIBUTING.md)

## License

[MIT](LICENSE)
