package main

import (
	"fmt"
	"sync"
)

func FanIn(chs ...<-chan int) <-chan int {
	out := make(chan int)
	var wg sync.WaitGroup
	for _, ch := range chs {
		wg.Add(1)
		go func(ch <-chan int) {
			defer wg.Done()
			for el := range ch {
				out <- el
			}
		}(ch)
	}

	go func() {
		wg.Wait()
		close(out)
	}()

	return out
}

func Push(ch chan<- int, s int) {
	for i := range s {
		ch <- i
	}
	close(ch)
}

func main() {
	fmt.Println("Start!")

	ch1 := make(chan int)
	ch2 := make(chan int)
	ch3 := make(chan int)
	go Push(ch1, 2)
	go Push(ch2, 5)
	go Push(ch3, 8)

	out := FanIn(ch1, ch2, ch3)
	for el := range out {
		fmt.Println(el)
	}
}
