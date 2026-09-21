# `internal/stub`

`internal/stub` embeds the static Python type declarations (`stargo.pyi`) for the stargo Starlark standard library and ensures zero drift between the Go implementation and editor autocompletion.

## Purpose

Starlark adheres to Python 3 syntax. By exporting a PEP 484 type stub (`stargo.pyi`), IDEs gain full code completion, parameter hints, and hover signatures without requiring a custom LSP daemon.

The command:

```bash
stargo stub > stargo.pyi
```

emits this file into a project root.

## Architecture

Instead of adding runtime reflection wrappers to every Go builtin function, stargo maintains a real `.pyi` file in this directory and compiles it directly into the binary with `//go:embed`.

## Maintenance workflow

The parity test (`stub_test.go`) enforces that `stargo.pyi` stays in lockstep with the Go standard library.

### Adding or modifying a standard library function

1. Implement the function in Go: Add or update built-in functions or constants in `internal/stdlib/<module>/`.
2. Run the test suite:

    ```bash
    go test ./internal/stub/...
    ```

    If `stargo.pyi` is missing the signature, `TestStub_Parity` fails immediately.

3. Update `internal/stub/stargo.pyi`: Add the typed declaration and docstring under the corresponding module section.
4. Confirm `go test ./internal/stub/...` passes by re-running the tests.
