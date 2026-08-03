package workerpool

import (
	"context"
	"sync"
)

// Pool is a bounded goroutine pool that limits concurrency.
type Pool struct {
	sem chan struct{}
}

// New creates a pool with the given max concurrency.
func New(maxWorkers int) *Pool {
	if maxWorkers < 1 {
		maxWorkers = 1
	}
	return &Pool{sem: make(chan struct{}, maxWorkers)}
}

// Task holds a unit of work and its result.
type Task[T any] struct {
	Index  int
	Result T
	Err    error
}

// Map runs fn for each input in parallel (bounded by pool size) and returns results in order.
func Map[In any, Out any](ctx context.Context, pool *Pool, inputs []In, fn func(ctx context.Context, in In) (Out, error)) []Task[Out] {
	results := make([]Task[Out], len(inputs))
	var wg sync.WaitGroup

	for i, input := range inputs {
		select {
		case <-ctx.Done():
			for j := i; j < len(inputs); j++ {
				results[j] = Task[Out]{Index: j, Err: ctx.Err()}
			}
			break
		case pool.sem <- struct{}{}:
		}

		wg.Add(1)
		go func(idx int, in In) {
			defer wg.Done()
			defer func() { <-pool.sem }()
			out, err := fn(ctx, in)
			results[idx] = Task[Out]{Index: idx, Result: out, Err: err}
		}(i, input)
	}

	wg.Wait()
	return results
}
