package runtime

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"sync"

	"go.starlark.net/starlark"
	"go.starlark.net/syntax"
)

// FileOptions defines the syntax and execution semantics enforced by the Starlark
// parser across stargo.
var FileOptions = &syntax.FileOptions{
	Set:       true,
	While:     true,
	Recursion: true,
}

// FileReader defines the signature for retrieving module source bytes.
type FileReader func(path string) ([]byte, error)

// stackFrame represents a single file currently being evaluated in the load stack.
//
// The canonical field holds the globally unique module identifier (such as
// "//routes/users.star"), which serves as the cycle-detection token and cache key.
// The path field maintains the virtual file path (such as "routes/users.star"),
// which is required to resolve sibling relative imports (like "./helpers.star")
// initiated by the executing script.
type stackFrame struct {
	canonical string
	path      string
}

// Engine coordinates the compilation, dependency resolution, caching, freezing,
// and execution of Starlark scripts across stargo.
//
// The engine operates in two distinct phases:
//
// During the boot phase, the engine recursively parses and evaluates entrypoint
// files and their dependencies. As each module completes evaluation, its exported
// symbols are frozen, making them permanently immutable.
//
// During the request phase, worker threads concurrently execute pre-compiled
// Starlark functions against request-specific contexts. Because the underlying
// module definitions are frozen, concurrent requests can read global functions,
// schemas, and configuration tables without acquiring read locks or risking data races.
type Engine struct {
	mu           sync.RWMutex
	projectRoot  string
	resolver     *Resolver
	threadPool   *ThreadPool
	predeclared  starlark.StringDict
	fileReader   FileReader
	packagePaths map[string]string

	// modules caches frozen module exports keyed by their canonical identifier.
	// Once evaluated, a module is never re-parsed or re-executed.
	modules map[string]starlark.StringDict

	// stack maintains the active chain of files being evaluated. It serves two
	// critical purposes: detecting circular dependency loops and providing the
	// caller location needed to anchor relative imports.
	stack []stackFrame

	nativeModules map[string]starlark.StringDict
	stdModules    map[string]starlark.StringDict
}

// EngineOption represents a functional configuration option for initializing an Engine.
type EngineOption func(*Engine)

// WithProjectRoot configures the base directory used to resolve root-relative
// imports (those prefixed with "//").
func WithProjectRoot(root string) EngineOption {
	return func(e *Engine) {
		e.projectRoot = path.Clean(root)
		e.resolver = NewResolver(e.projectRoot)
	}
}

// WithFileReader overrides the source file reader. This is primarily used in testing
// to inject in-memory scripts or in compiled binaries to read from embedded filesystems.
func WithFileReader(reader FileReader) EngineOption {
	return func(e *Engine) {
		if reader != nil {
			e.fileReader = reader
		}
	}
}

// WithPredeclared injects global identifiers into the environment of every module.
//
// Predeclared symbols behave like built-in language primitives and can be referenced
// directly by Starlark scripts without an explicit load statement.
func WithPredeclared(dict starlark.StringDict) EngineOption {
	return func(e *Engine) {
		e.predeclared = dict
	}
}

// WithNativeModule registers a compiled Go module under the "@native//" domain.
//
// Native modules provide performant Go implementations of capabilities that
// Starlark cannot natively execute, such as cryptographic operations, raw network
// sockets, or hardware interactions.
func WithNativeModule(name string, exports starlark.StringDict) EngineOption {
	return func(e *Engine) {
		e.nativeModules[name] = exports
	}
}

// WithStdModule registers an official stargo standard library module under the
// "@std//" domain (such as "@std//route.star" or "@std//schema.star").
func WithStdModule(name string, exports starlark.StringDict) EngineOption {
	return func(e *Engine) {
		e.stdModules[name] = exports
	}
}

// WithPackageMapping associates an external package identifier (such as "@dice")
// with a concrete directory on disk. This is used to map third-party packages
// declared in starapi.toml or vendored directories into the module resolver.
func WithPackageMapping(pkgName, dirPath string) EngineOption {
	return func(e *Engine) {
		e.packagePaths[pkgName] = path.Clean(dirPath)
	}
}

// WithThreadPool specifies a custom thread pool for executing functions after
// initialization. If omitted, NewEngine constructs a default pool.
func WithThreadPool(pool *ThreadPool) EngineOption {
	return func(e *Engine) {
		if pool != nil {
			e.threadPool = pool
		}
	}
}

// NewEngine constructs a Starlark runtime engine configured with sensible defaults,
// including a standard os.ReadFile loader and a local project root.
func NewEngine(opts ...EngineOption) *Engine {
	e := &Engine{
		projectRoot:   ".",
		fileReader:    os.ReadFile,
		modules:       make(map[string]starlark.StringDict),
		nativeModules: make(map[string]starlark.StringDict),
		stdModules:    make(map[string]starlark.StringDict),
		packagePaths:  make(map[string]string),
	}

	for _, opt := range opts {
		opt(e)
	}

	if e.resolver == nil {
		e.resolver = NewResolver(e.projectRoot)
	}
	if e.threadPool == nil {
		e.threadPool = NewThreadPool()
	}

	return e
}

// Load compiles an entrypoint file (such as "main.star") and all transitively loaded
// modules into frozen global environments.
//
// It runs synchronously on a dedicated compiler thread. The engine mutex is held
// for the duration of the compile process to ensure safe initialization of shared
// caches and internal registries.
func (e *Engine) Load(entrypoint string) (starlark.StringDict, error) {
	e.mu.Lock()
	defer e.mu.Unlock()

	// Dedicated thread used exclusively during boot-time evaluation.
	// The Print hook redirects Starlark print() calls to structured logs.
	thread := &starlark.Thread{
		Name:  "stargo-boot-compiler",
		Print: defaultPrintHook,
	}

	// Starlark's Load hook is bound once on the thread. Whenever the interpreter
	// encounters a load() call, it delegates back to e.load, passing the file path
	// currently residing at the top of the evaluation stack as the caller context.
	thread.Load = func(_ *starlark.Thread, importPath string) (starlark.StringDict, error) {
		return e.load(thread, importPath, e.callerPath())
	}

	return e.load(thread, entrypoint, "")
}

// load coordinates the five-phase compilation lifecycle for any module reference:
// canonical path resolution, cache validation, cycle detection, execution, and freezing.
func (e *Engine) load(thread *starlark.Thread, importPath, callerPath string) (starlark.StringDict, error) {
	// Translate the raw import string into its canonical representation based on its domain.
	mod, err := e.resolver.Resolve(importPath, callerPath)
	if err != nil {
		return nil, err
	}

	// Return cached exports immediately if this module has already completed evaluation.
	// This ensures shared dependencies (such as diamond dependencies) are evaluated once.
	if cached, ok := e.modules[mod.Canonical]; ok {
		return cached, nil
	}

	// Verify the module is not currently evaluating further up the active stack.
	// Re-encountering an in-flight canonical path indicates an unresolvable circular import.
	if e.inStack(mod.Canonical) {
		return nil, fmt.Errorf("circular import detected: %s -> %s", e.stackTrace(), mod.Canonical)
	}

	// Evaluate the module according to its category.
	var exports starlark.StringDict
	switch mod.Category {
	case CategoryNative:
		exports, err = e.getNative(mod.Name)
	case CategoryStd:
		exports, err = e.getStd(mod.Name)
	case CategoryRootRelative, CategoryRelative, CategoryPackage:
		exports, err = e.evalFile(thread, mod)
	default:
		return nil, fmt.Errorf("unsupported module category: %v", mod.Category)
	}

	if err != nil {
		return nil, err
	}

	// Freeze all exported variables, dictionaries, lists, and functions.
	// In Starlark, freezing mutates internal flags to make values permanently read-only.
	// Any subsequent attempt by request handlers to mutate these values will fail immediately.
	exports.Freeze()
	e.modules[mod.Canonical] = exports

	return exports, nil
}

// evalFile retrieves source bytes from the file reader, tracks the module on the
// execution stack, and compiles it with Starlark's interpreter.
func (e *Engine) evalFile(thread *starlark.Thread, mod ResolvedModule) (starlark.StringDict, error) {
	diskPath, err := e.resolveDiskPath(mod)
	if err != nil {
		return nil, err
	}

	src, err := e.fileReader(diskPath)
	if err != nil {
		return nil, fmt.Errorf("read module %s (%s): %w", mod.Canonical, diskPath, err)
	}

	// Push onto the stack so relative imports initiated by this file know their origin,
	// and downstream imports can detect circular references back to this file.
	e.stack = append(e.stack, stackFrame{canonical: mod.Canonical, path: mod.Path})
	defer func() {
		e.stack = e.stack[:len(e.stack)-1]
	}()

	return starlark.ExecFileOptions(FileOptions, thread, mod.Canonical, src, e.predeclared)
}

// getNative retrieves a registered Go plugin module.
func (e *Engine) getNative(name string) (starlark.StringDict, error) {
	exports, ok := e.nativeModules[name]
	if !ok {
		return nil, fmt.Errorf("native module @native//%s is not registered", name)
	}
	return exports, nil
}

// getStd retrieves an engine standard library module.
func (e *Engine) getStd(name string) (starlark.StringDict, error) {
	exports, ok := e.stdModules[name]
	if !ok {
		return nil, fmt.Errorf("standard library module @std//%s.star is not registered", name)
	}
	return exports, nil
}

// callerPath returns the file path of the module actively compiling at the top of the stack.
// This path is needed by the resolver to handle relative imports ("./" and "../").
func (e *Engine) callerPath() string {
	if len(e.stack) == 0 {
		return ""
	}
	return e.stack[len(e.stack)-1].path
}

// inStack reports whether a canonical module path is currently present on the evaluation stack.
func (e *Engine) inStack(canonical string) bool {
	return slices.ContainsFunc(e.stack, func(f stackFrame) bool {
		return f.canonical == canonical
	})
}

// stackTrace renders the active chain of loading modules into a human-readable trace.
func (e *Engine) stackTrace() string {
	parts := make([]string, len(e.stack))
	for i, f := range e.stack {
		parts[i] = f.canonical
	}
	return strings.Join(parts, " -> ")
}

// resolveDiskPath maps a virtual module reference to a physical path on the host filesystem.
func (e *Engine) resolveDiskPath(mod ResolvedModule) (string, error) {
	switch mod.Category {
	case CategoryRootRelative, CategoryRelative:
		// Root-relative and relative modules both resolve relative to the project root directory.
		return filepath.Join(e.projectRoot, filepath.FromSlash(mod.Path)), nil

	case CategoryPackage:
		// Packages resolve either to an explicit local path override or the default vendor directory.
		baseDir, ok := e.packagePaths[mod.Name]
		if !ok {
			baseDir = filepath.Join(e.projectRoot, "vendor", mod.Name)
		}
		return filepath.Join(baseDir, filepath.FromSlash(mod.Path)), nil

	default:
		return "", fmt.Errorf("module %s is not backed by a filesystem file", mod.Canonical)
	}
}

// Exec invokes a compiled Starlark function on an isolated worker thread from the pool.
//
// A defer block recovers from any panics triggered inside Go built-ins, converting
// runtime crashes into standard Go errors so the parent server process remains stable.
func (e *Engine) Exec(
	ctx context.Context,
	fn starlark.Callable,
	args starlark.Tuple,
	kwargs []starlark.Tuple,
) (result starlark.Value, err error) {
	if fn == nil {
		return nil, errors.New("cannot execute nil callable")
	}

	thread := e.threadPool.Acquire(ctx)
	defer e.threadPool.Release(thread)

	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("panic during Starlark execution: %v", r)
		}
	}()

	return starlark.Call(thread, fn, args, kwargs)
}

// Module retrieves an already-compiled module's frozen exports from the cache.
// Returns false if the module has not been loaded.
func (e *Engine) Module(canonical string) (starlark.StringDict, bool) {
	e.mu.RLock()
	defer e.mu.RUnlock()

	mod, ok := e.modules[canonical]
	return mod, ok
}
