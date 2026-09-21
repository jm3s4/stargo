# Contributing to stargo

Thanks for considering contributing to stargo.

The main goal is to keep the runtime fast, simple, and boring to operate. It mostly follows [Effective Go](https://go.dev/doc/effective_go) principles. If you've read through the codebase, you probably noticed that complex abstractions, heavy dependency trees, or layers of factories are avoided as much as possible. If something can be done in 20 lines of clear, standard Go, is preferred that over engineering a new interface or generic helper.

Please read this brief guide before opening a PR.

## Things to keep in mind

### Starlark is for logic, Go is for heavy lifting

Starlark handles routing, parameter mapping, schema contracts, and conditionals. Go handles the raw socket limits, connection pools, crypto, and JSON encoding. Don't write heavy loops or math in Starlark when Go can do it natively.

### Freezing semantics are fundamental

Starlark scripts run once when the server boots, and then everything is frozen in immutable memory. This is how lock-free concurrency across goroutines is obtained. Never introduce global mutable Go state that Starlark handlers can alter at request time without thread safety.

### Comments matter

- <https://go.dev/blog/godoc>

## Setting up your environment

This project uses [Taskfile](https://taskfile.dev).

## The `stargo.pyi` rule

- [README.md](./internal/stub/README.md)

## Pull requests and commits

- **Keep PRs small:** It's easier to review a PR that does one thing well than a massive 800-line diff touching five subsystems.
- **Add tests:** If you fix a bug, write a test showing the bug and how your code fixes it. If you add a feature, test the happy path and the edge cases.
- **Commit style:** Try to follow [Conventional Commits](https://www.conventionalcommits.org/en/v1.0.0/) so release notes can be generated automatically:

```text
feat(sql): add connection max lifetime support
fix(server): handle ipv6 host bindings properly
test(stream): add keep-alive heartbeat test
docs(env): update typed getter examples
```

If it's a breaking change, add an exclamation mark:

```text
feat(schema)!: change float multiple_of validation behavior
```

## Using AI tools

AI has taken the fun out of software development, but it's still fine to use it for boilerplate, writing test tables, or refactoring as long as you don't "vibe code" and dump a 500-line unreviewed AI hallucination into a PR. You are responsible for every line of code you submit. If the code introduces unnecessary interfaces, leaks memory, or ignores context cancellation, you will be expected to address it during the code review. Make sure you understand the code you're submitting.

Also, please don't commit your personal editor or AI config files (like `.cursor/`, `.vscode/`, or `CLAUDE.md`).

## License

By contributing to stargo, you agree that your code will be licensed under the project's [MIT License](LICENSE).
