package main

import (
	"context"
	"fmt"
	"math/rand"
	"runtime"
	"time"

	"golang.org/x/sync/errgroup"
)

const (
	MAX_WORKERS = 10
)

type DataFetcher struct{}

type Result struct {
	URL  string
	Body []byte
	Err  error
}

func (f *DataFetcher) FetchURL(ctx context.Context, url string) ([]byte, error) {
	t := time.NewTimer(time.Duration(rand.Intn(2000)) * time.Millisecond)
	defer t.Stop()

	select {
	case <-t.C:
		if rand.Intn(10) > 8 {
			return nil, fmt.Errorf("failed to fetch %s", url)
		}
		return []byte("this is a fake response"), nil
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}
func (f *DataFetcher) FetchWorkerPool(ctx context.Context, urls []string) <-chan Result {
	results := make(chan Result, MAX_WORKERS*2)
	g, ctx := errgroup.WithContext(ctx)
	jobs := make(chan string)

	// dispatcher
	go func() {
		defer close(jobs)
		for _, url := range urls {
			select {
			case <-ctx.Done():
				return
			case jobs <- url:
			}
		}
	}()
	// workerPool
	for range MAX_WORKERS {
		g.Go(func() error {
			for url := range jobs {
				body, err := f.FetchURL(ctx, url)

				select {
				case results <- Result{URL: url, Body: body, Err: err}:
				case <-ctx.Done():
					return ctx.Err()
				}
				if err != nil {
					return err
				}
			}
			return nil
		})
	}
	// cleanup
	go func() {
		if err := g.Wait(); err != nil {
			fmt.Printf("Fetch group stopped with error: %v\n", err)
		}
		close(results)
	}()
	return results
}

func (f *DataFetcher) FetchSemaphore(ctx context.Context, urls []string) <-chan Result {
	results := make(chan Result, MAX_WORKERS*2)

	g, ctx := errgroup.WithContext(ctx)

	semaphore := make(chan struct{}, MAX_WORKERS)

	go func() {
		for _, url := range urls {

			//lock till there is a valid worker
			semaphore <- struct{}{}

			g.Go(func() error {
				// releas the worker
				defer func() { <-semaphore }()

				body, err := f.FetchURL(ctx, url)

				select {
				case results <- Result{URL: url, Body: body, Err: err}:
				case <-ctx.Done():
					return ctx.Err()
				}

				// cancel signal to all context
				return err
			})
		}

		// wait for them all
		err := g.Wait()
		if err != nil {
			fmt.Printf("Fetch group stopped with error: %v\n", err)
		}

		// close the channel
		close(results)
	}()

	//works as async func call
	return results
}

func (f *DataFetcher) Fetch(ctx context.Context, urls []string) <-chan Result {
	// if rand.Intn(2) == 0 {
	return f.FetchSemaphore(ctx, urls)
	// }
	// return f.FetchWorkerPool(ctx, urls)
}

func main() {
	fetcher := &DataFetcher{}
	urls := make([]string, 50)
	for i := range urls {
		urls[i] = fmt.Sprintf("https://jsonplaceholder.typicode.com/todos/%d", (i%200)+1)
	}
	fmt.Printf("--- Starting Baseline Goroutines: %d ---\n", runtime.NumGoroutine())

	// TEST 1: The Forgotten Sender (Slow/Early Exit Consumer)
	// We start 50 fetchers but only read 1 result, then cancel.
	fmt.Println("\nRunning Test 1: Forgotten Sender...")
	ctx, cancel := context.WithCancel(context.Background())

	results := fetcher.Fetch(ctx, urls)

	// Consume only one result and then "abandon" the channel
	if res, ok := <-results; ok {
		fmt.Printf("Received first result: %s (Err: %v)\n", res.URL, res.Err)
	}

	fmt.Println("Canceling context and stopping consumption early...")
	cancel()

	// Give the system a moment to cleanup
	time.Sleep(500 * time.Millisecond)
	fmt.Printf("Goroutines after cleanup: %d (Should be near baseline)\n", runtime.NumGoroutine())

	// TEST 2: Cancellation Before First Receive
	fmt.Println("\nRunning Test 2: Immediate Cancellation...")
	ctx2, cancel2 := context.WithCancel(context.Background())
	cancel2() // Cancel immediately

	results2 := fetcher.Fetch(ctx2, urls)
	count := 0
	for range results2 {
		count++
	}
	fmt.Printf("Received %d results from immediately canceled context.\n", count)

	fmt.Printf("\n--- Final Goroutine Count: %d ---\n", runtime.NumGoroutine())
}
