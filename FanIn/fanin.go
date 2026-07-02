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

func FanIn(ctx context.Context, chs ...<-chan int) <-chan int {
	out := make(chan int)
	var wg sync.WaitGroup
	for _, ch := range chs {
		wg.Add(1)
		go func(ch <-chan int) {
			defer wg.Done()
			time.Sleep(1 * time.Second)
			for {
				select {
				case <-ctx.Done(): // проверка ctx без 50% шанса
					return
				default:
				}
				select {
				case <-ctx.Done():
					return
				case el, ok := <-ch:
					if !ok {
						return
					}
					out <- el
				}
			}
		}(ch)
	}

	go func() {
		wg.Wait()
		close(out)
	}()

	return out
}

func Push(ctx context.Context, ch chan<- int, s int) {
	defer close(ch)
	for i := range s {
		select {
		case <-ctx.Done(): // проверка ctx без 50% шанса
			return
		default:
		}
		select {
		case <-ctx.Done():
			return
		case ch <- i:
		}
	}

}

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	fmt.Println("Start!")

	ch1 := make(chan int)
	ch2 := make(chan int)
	ch3 := make(chan int)
	go Push(ctx, ch1, 2)
	go Push(ctx, ch2, 5)
	go Push(ctx, ch3, 8)

	out := FanIn(ctx, ch1, ch2, ch3)
	for el := range out {
		fmt.Println(el)
	}
	fmt.Println("Finished")
}
