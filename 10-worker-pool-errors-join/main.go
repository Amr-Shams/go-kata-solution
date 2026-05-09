package main

import (
	"context"
	"errors"
	"sync"
)

const (
	MAX_WORKERS = 5
	MAX_JOBS    = 10
)

type Job func(ctx context.Context) error

type Pool struct {
	fastFail   bool
	maxWorkers int
}

// mode is fast fail or continue
func (p *Pool) Run(ctx context.Context, jobs <-chan Job) error {
	// Create a derived context so we can signal workers to stop
	// internally if we hit an error in fail-fast mode.
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	var (
		wg   sync.WaitGroup
		mu   sync.Mutex
		errs []error
	)

	// drain teh channel of the jobs is the resp of the caller it's the ownership of the caller
	for range p.maxWorkers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for {
				select {
				case <-ctx.Done():
					return
				case job, ok := <-jobs:
					if !ok {
						return
					}
					if err := job(ctx); err != nil {
						mu.Lock()
						errs = append(errs, err)
						mu.Unlock()
						if p.fastFail {
							cancel()
							return
						}
					}
				}
			}
		}()
	}
	wg.Wait()

	return errors.Join(errs...)
}

func main() {
	p := &Pool{
		fastFail:   true,
		maxWorkers: MAX_WORKERS,
	}

	jobs := make(chan Job, MAX_JOBS)
	for i := 1; i <= MAX_JOBS; i++ {
		id := i
		jobs <- func(ctx context.Context) error {
			if id == 3 {
				return errors.New("job 3 failed")
			}
			return nil
		}
	}
	close(jobs)

	err := p.Run(context.Background(), jobs)
	if err != nil {
		println("Pool finished with error:", err.Error())
	} else {
		println("Pool finished successfully")
	}
}
