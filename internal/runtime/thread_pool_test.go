package runtime_test

import (
	"context"
	"sync"
	"testing"

	"go.starlark.net/starlark"
	"go.starlark.net/syntax"

	"github.com/ju4n97/stargo/internal/runtime"
)

type customCtxKey struct{}

// TestThreadPool_AcquireAndRelease verifies thread retrieval, context binding, and memory purging.
func TestThreadPool_AcquireAndRelease(t *testing.T) {
	t.Parallel()

	pool := runtime.NewThreadPool(runtime.WithThreadName("test-worker"))
	ctx := context.WithValue(context.Background(), customCtxKey{}, "req_123")

	thread := pool.Acquire(ctx)
	if thread == nil {
		t.Fatal("expected non-nil thread from Acquire")
	}

	if thread.Name != "test-worker" {
		t.Errorf("Name = %q, want test-worker", thread.Name)
	}

	retrievedCtx, ok := runtime.ContextFromThread(thread)
	if !ok || retrievedCtx.Value(customCtxKey{}) != "req_123" {
		t.Errorf("ContextFromThread() failed to retrieve context")
	}

	pool.Release(thread)

	purgedCtx, hasCtx := runtime.ContextFromThread(thread)
	if hasCtx || purgedCtx != nil {
		t.Errorf("expected context to be cleared on Release, got %v", purgedCtx)
	}
}

// TestThreadPool_CustomPrintHook verifies print statement interception.
func TestThreadPool_CustomPrintHook(t *testing.T) {
	t.Parallel()

	var mu sync.Mutex
	var captured []string

	pool := runtime.NewThreadPool(
		runtime.WithPrintHook(func(_ *starlark.Thread, msg string) {
			mu.Lock()
			captured = append(captured, msg)
			mu.Unlock()
		}),
	)

	thread := pool.Acquire(context.Background())
	defer pool.Release(thread)

	fileOpts := &syntax.FileOptions{}
	_, err := starlark.ExecFileOptions(fileOpts, thread, "test.star", `print("debug message")`, nil)
	if err != nil {
		t.Fatalf("ExecFileOptions failed: %v", err)
	}

	mu.Lock()
	defer mu.Unlock()
	if len(captured) != 1 || captured[0] != "debug message" {
		t.Errorf("captured print = %v, want ['debug message']", captured)
	}
}

// TestThreadPool_ConcurrentAcquire verifies thread isolation across goroutines.
func TestThreadPool_ConcurrentAcquire(t *testing.T) {
	t.Parallel()

	pool := runtime.NewThreadPool()
	const workers = 40
	var wg sync.WaitGroup
	wg.Add(workers)

	for i := range workers {
		go func(id int) {
			defer wg.Done()

			ctx := context.WithValue(context.Background(), customCtxKey{}, id)
			thread := pool.Acquire(ctx)

			c, ok := runtime.ContextFromThread(thread)
			if !ok || c.Value(customCtxKey{}) != id {
				t.Errorf("worker %d context corrupted: %v", id, c)
			}

			pool.Release(thread)
		}(i)
	}

	wg.Wait()
}
