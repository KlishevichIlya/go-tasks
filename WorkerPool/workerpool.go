package main

import (
	"context"
	"errors"
	"fmt"
	"math/rand"
	"sync"
	"time"
)

type Result struct {
	URL    string
	Status int
	Err    error
}

type Job struct {
	Id  int
	Url string
}

// fetch имитирует HTTP-запрос. Менять её нельзя.
func fetch(ctx context.Context, url string) (int, error) {
	delay := time.Duration(rand.Intn(500)) * time.Millisecond
	select {
	case <-time.After(delay):
	case <-ctx.Done():
		return 0, ctx.Err()
	}
	if rand.Intn(10) == 0 {
		return 0, errors.New("connection refused")
	}
	return 200, nil
}

// Реализация семафора. Создаем множество горутин,
// но одновременно работает не больше N
// Process обходит urls не более чем в workers горутин одновременно.
// func Process(ctx context.Context, urls []string, workers int) []Result {
// 	if workers < 1 {
// 		return nil
// 	}
// 	result := make([]Result, len(urls))
// 	pool := make(chan struct{}, workers)
// 	for range workers {
// 		pool <- struct{}{}
// 	}

// 	for i, url := range urls {
// 		select {
// 		case <-pool:
// 		case <-ctx.Done():
// 			result[i] = Result{URL: url, Err: ctx.Err(), Status: 0}
// 			continue
// 		}
// 		go func() {
// 			defer func() {
// 				pool <- struct{}{}
// 			}()
// 			res, err := fetch(ctx, url)
// 			result[i] = Result{URL: url, Err: err, Status: res}
// 		}()
// 	}
// 	for range workers {
// 		<-pool
// 	}
// 	return result
// }

func Process(ctx context.Context, urls []string, workers int) ([]Result, error) {
	if workers < 1 {
		panic("wokers number is less that 1")
	}
	ctx, cancel := context.WithCancelCause(ctx)
	defer cancel(nil)
	result := make([]Result, len(urls))
	jobs := make(chan Job)
	wg := sync.WaitGroup{}
	wg.Add(workers)
	for range workers {
		go func() {
			defer wg.Done()
			for job := range jobs {
				res, err := fetch(ctx, job.Url)
				if err != nil {
					cancel(err)
				}
				result[job.Id] = Result{URL: job.Url, Err: err, Status: res}
			}
		}()
	}

	for i, url := range urls {
		if ctx.Err() != nil {
			result[i] = Result{URL: url, Status: 0, Err: ctx.Err()}
			continue
		}
		select {
		case <-ctx.Done():
			result[i] = Result{URL: url, Status: 0, Err: ctx.Err()}
		case jobs <- Job{Id: i, Url: url}:
		}
	}
	close(jobs)

	wg.Wait()
	return result, context.Cause(ctx)
}

func main() {
	urls := make([]string, 50)
	for i := range urls {
		urls[i] = fmt.Sprintf("https://example.com/page/%d", i)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	start := time.Now()
	results, _ := Process(ctx, urls, 5)
	fmt.Printf("done in %v, got %d results\n", time.Since(start), len(results))
}
