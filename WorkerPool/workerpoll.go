package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"
)

type Job struct {
	ID int
}

type WorkerPoll struct {
	c       int
	jobs    chan Job
	results chan Result
	wg      sync.WaitGroup
	wpOnce  sync.Once
	resOnce sync.Once
}

type Result struct {
	jobId    int
	workerId int
}

func NewWorkerPull(s int) *WorkerPoll {
	return &WorkerPoll{
		c: s,
	}
}

func (wp *WorkerPoll) Start(ctx context.Context) {
	wp.jobs = make(chan Job, 100)
	wp.results = make(chan Result, 3)

	for i := 1; i <= wp.c; i++ {
		id := i
		wp.wg.Go(func() {
			for {
				select {
				case <-ctx.Done():
					return
				default:
				}
				select {
				case <-ctx.Done():
					return
				case el, ok := <-wp.jobs:
					if !ok {
						return
					}
					fmt.Printf("Worker %d started job %d\n", id, el.ID)
					time.Sleep(1 * time.Second)
					fmt.Printf("Worker %d finished job %d\n", id, el.ID)
					time.Sleep(1 * time.Second)
					select {
					case <-ctx.Done():
						return
					case wp.results <- Result{jobId: el.ID, workerId: id}:
					}
				}
			}

		})
	}

}

func (wp *WorkerPoll) Submit(j Job) {
	wp.jobs <- j
}

func (wp *WorkerPoll) Stop() {
	wp.wpOnce.Do(func() {
		close(wp.jobs)
	})
}

func (wp *WorkerPoll) Results() <-chan Result {
	wp.resOnce.Do(func() {
		go func() {
			wp.wg.Wait()
			close(wp.results)
		}()
	})
	return wp.results
}

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// ручной способ отмены контекста.
	// ctx, cancel := context.WithCancel(context.Background())
	// defer cancel()
	// note := make(chan os.Signal, 1)
	// signal.Notify(note, os.Interrupt, syscall.SIGTERM)
	// go func() {
	// 	<-note
	// 	fmt.Println("Catch cancellation")
	// 	cancel()
	// }()

	wp := NewWorkerPull(3)
	wp.Start(ctx)

	for i := range 10 {
		wp.Submit(Job{ID: i})
	}

	wp.Stop()

	for e := range wp.Results() {
		fmt.Println(e)
	}

	fmt.Println("My work finished! Bye...")
}
