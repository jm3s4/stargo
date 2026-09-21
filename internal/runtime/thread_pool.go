package runtime

import (
	"context"
	"log/slog"
	"sync"

	"go.starlark.net/starlark"
)

// ThreadPool manages reusable Starlark threads.
//
// A [starlark.Thread] is not safe for concurrent use. The pool gives each
// request its own thread while avoiding allocations under load.
type ThreadPool struct {
	pool       sync.Pool
	printFn    func(thread *starlark.Thread, msg string)
	threadName string
}

// ThreadPoolOption configures a ThreadPool.
type ThreadPoolOption func(*ThreadPool)

// WithThreadName sets the name used for threads in stack traces.
// Defaults to "stargo-worker".
func WithThreadName(name string) ThreadPoolOption {
	return func(p *ThreadPool) {
		if name != "" {
			p.threadName = name
		}
	}
}

// WithPrintHook overrides how Starlark print() calls are handled.
func WithPrintHook(fn func(thread *starlark.Thread, msg string)) ThreadPoolOption {
	return func(p *ThreadPool) {
		if fn != nil {
			p.printFn = fn
		}
	}
}

// NewThreadPool initializes a pool of reusable Starlark threads.
// By default, print() output is routed to slog with caller location and request context.
func NewThreadPool(opts ...ThreadPoolOption) *ThreadPool {
	tp := &ThreadPool{
		threadName: "stargo-worker",
		printFn:    defaultPrintHook,
	}

	for _, opt := range opts {
		opt(tp)
	}

	tp.pool.New = func() any {
		return &starlark.Thread{
			Name:  tp.threadName,
			Print: tp.printFn,
		}
	}

	return tp
}

// defaultPrintHook uses slog to log Starlark print() output.
// It includes the thread's call stack and request context.
func defaultPrintHook(thread *starlark.Thread, msg string) {
	ctx, _ := ContextFromThread(thread)
	if ctx == nil {
		ctx = context.Background()
	}

	var attrs []any
	attrs = append(attrs, slog.String("source", "starlark"))

	stack := thread.CallStack()
	if len(stack) > 0 {
		top := stack[len(stack)-1]
		attrs = append(attrs,
			slog.String("file", top.Pos.Filename()),
			slog.Int("line", int(top.Pos.Line)),
		)
	}

	slog.InfoContext(ctx, msg, attrs...)
}

const contextLocalKey = "stargo.context"

// Acquire gets a thread from the pool and attaches the request context.
//
//	thread := pool.Acquire(r.Context())
//	defer pool.Release(thread)
func (tp *ThreadPool) Acquire(ctx context.Context) *starlark.Thread {
	thread := tp.pool.Get().(*starlark.Thread)
	if ctx == nil {
		ctx = context.Background()
	}
	thread.SetLocal(contextLocalKey, ctx)

	// Prevent runaway infinite loops
	thread.SetMaxExecutionSteps(1_000_000)

	return thread
}

// Release clears request state and puts the thread back in the pool.
func (tp *ThreadPool) Release(thread *starlark.Thread) {
	if thread == nil {
		return
	}

	// Purge request context to prevent cross-request leaks
	thread.SetLocal(contextLocalKey, nil)

	tp.pool.Put(thread)
}

// ContextFromThread returns the request context bound to a thread, if any.
func ContextFromThread(thread *starlark.Thread) (context.Context, bool) {
	if thread == nil {
		return nil, false
	}

	val := thread.Local(contextLocalKey)
	if val == nil {
		return nil, false
	}

	ctx, ok := val.(context.Context)
	return ctx, ok
}
