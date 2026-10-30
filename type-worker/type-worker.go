package main

import (
	"context"
	"fmt"
	"math/rand"
	"sync"
	"time"
)

// main запускает несколько горутин-воркеров, каждая выполняет некоторую работу и отправляет результат в канал.
// Горутина-монитор читает результаты и выводит их.
//
// Необходимо реализовать механизм graceful shutdown по таймауту в 3 секунды:
// - воркеры, не успевшие завершить работу, должны остановиться корректно
// - все результаты, которые воркеры успели создать до таймаута, должны быть выведены
// - все каналы должны быть корректно закрыты при завершении программы, не должно быть паник и утечек горутин
// - main должен дожидаться завершения всех горутин перед выходом
// - если воркеры закончили работу до истечения таймаута, то программа должна заканчивать работу не дожидаясь таймаута

type Task struct {
	ID      int
	Payload string
}

type Result struct {
	TaskID   int
	Output   string
	WorkerID int
}

func worker(ctx context.Context, id int, task Task, results chan<- Result) {
	duration := time.Duration(rand.Intn(7)+1) * time.Second
	select {
	case <-time.After(duration):
	case <-ctx.Done():
		return
	}

	result := Result{
		TaskID:   task.ID,
		Output:   fmt.Sprintf("processed: %s", task.Payload),
		WorkerID: id,
	}

	select {
	case <-ctx.Done():
		return
	case results <- result:
	}
}

func monitor(ctx context.Context, results <-chan Result) {
	for {
		select {
		case r, ok := <-results:
			if !ok {
				return
			}
			fmt.Printf("[worker %d] task %d → %s\n", r.WorkerID, r.TaskID, r.Output)
		case <-ctx.Done():
			for {
				r, ok := <-results
				if !ok {
					return
				}
				fmt.Printf("[worker %d] task %d → %s\n", r.WorkerID, r.TaskID, r.Output)
			}
		}
	}
}

func main() {
	var workerWg sync.WaitGroup
	var wg sync.WaitGroup
	tasks := []Task{
		{ID: 1, Payload: "task-1"},
		{ID: 2, Payload: "task-2"},
		{ID: 3, Payload: "task-3"},
		{ID: 4, Payload: "task-4"},
		{ID: 5, Payload: "task-5"},
	}

	results := make(chan Result, len(tasks))
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	wg.Add(len(tasks))
	workerWg.Add(len(tasks))
	for i, task := range tasks {
		go func() {
			defer workerWg.Done()
			defer wg.Done()
			worker(ctx, i+1, task, results)
		}()
	}

	go func() {
		workerWg.Wait()
		select {
		case <-ctx.Done():
		default:
			cancel()
		}
		close(results)
	}()

	wg.Add(1)
	go func() {
		defer wg.Done()
		monitor(ctx, results)
	}()

	wg.Wait()
	fmt.Println("done")
}
