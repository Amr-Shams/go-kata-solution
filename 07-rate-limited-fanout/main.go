package main

import (
	"context"
	"fmt"
	"log"
	"sync"
	"time"

	"golang.org/x/sync/semaphore"
	"golang.org/x/time/rate"
)

type RequestController struct {
	rateLimiter *rate.Limiter
	inflightSem *semaphore.Weighted
}

func NewRequestController(qps float64, burst int, maxInflight int64) *RequestController {
	return &RequestController{
		rateLimiter: rate.NewLimiter(rate.Limit(qps), burst),
		inflightSem: semaphore.NewWeighted(maxInflight),
	}
}

func (c *RequestController) ExecuteTask(ctx context.Context, weight int64, id int) error {
	// --- STAGE 1: Rate Limiting (QPS) ---
	// Wait() blocks until a token is available or the context is cancelled.
	// This respects your QPS without manual sleep loops.
	if err := c.rateLimiter.Wait(ctx); err != nil {
		return fmt.Errorf("rate limit wait failed: %w", err)
	}

	// --- STAGE 2: Max In-flight (Concurrency) ---
	// Acquire() blocks if the current weight in-flight exceeds maxInflight.
	if err := c.inflightSem.Acquire(ctx, weight); err != nil {
		return fmt.Errorf("could not acquire semaphore: %w", err)
	}

	// Ensure we release the weight once the work is done
	defer c.inflightSem.Release(weight)

	// --- STAGE 3: The Actual Work ---
	log.Printf("[Task %d] Processing with weight %d...", id, weight)

	// In a real app, this would be your DB call or API request.
	// The semaphore keeps this goroutine "in-flight" until this function returns.
	doRealWork(ctx)

	return nil
}

func doRealWork(ctx context.Context) {
	// Simulating work that takes time
	select {
	case <-ctx.Done():
	case <-time.After(time.Second):
	}
}
func main() {
	// 1. Setup the controller
	// Limit: 5 requests per second (QPS)
	// Max In-flight: 10 units of "weight" total
	ctrl := NewRequestController(5, 1, 10)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	var wg sync.WaitGroup
	numRequests := 50

	for i := 1; i <= numRequests; i++ {
		wg.Add(1)

		// Capture the loop variable for the goroutine
		taskID := i
		// We'll give each task a weight (some heavy, some light)
		weight := int64((taskID % 3) + 1)

		go func() {
			defer wg.Done()

			// This call handles the QPS wait and the Semaphore acquire internally
			err := ctrl.ExecuteTask(ctx, weight, taskID)
			if err != nil {
				fmt.Printf("Task %d failed: %v\n", taskID, err)
			}
		}()
	}

	// Wait for all n goroutines to finish their work
	wg.Wait()
	fmt.Println("All requests processed.")
}
