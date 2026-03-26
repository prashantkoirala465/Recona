package worker

import "sync"

// Run executes all job functions using numWorkers goroutines.
// It blocks until all jobs complete.
func Run(numWorkers int, jobs []func()) {
	if len(jobs) == 0 {
		return
	}

	ch := make(chan func(), len(jobs))
	for _, job := range jobs {
		ch <- job
	}
	close(ch)

	var wg sync.WaitGroup
	for i := 0; i < numWorkers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for job := range ch {
				job()
			}
		}()
	}
	wg.Wait()
}

// RunWithResults executes all job functions and collects their return values.
// Results are returned in arbitrary order.
func RunWithResults[T any](numWorkers int, jobs []func() T) []T {
	if len(jobs) == 0 {
		return nil
	}

	ch := make(chan func() T, len(jobs))
	for _, job := range jobs {
		ch <- job
	}
	close(ch)

	resultCh := make(chan T, len(jobs))

	var wg sync.WaitGroup
	for i := 0; i < numWorkers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for job := range ch {
				resultCh <- job()
			}
		}()
	}
	wg.Wait()
	close(resultCh)

	var results []T
	for r := range resultCh {
		results = append(results, r)
	}
	return results
}
