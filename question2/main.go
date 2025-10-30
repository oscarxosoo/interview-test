package main

import (
	"fmt"
	"sync"
	"time"
)

func workerA(changeInterval chan<- bool, wg *sync.WaitGroup) {
	defer wg.Done()
	for i := 1; i <= 5; i++ {
		fmt.Println("Hello World A")
		time.Sleep(10 * time.Second)
	}
	fmt.Println("A finished 5 times, notifying B...")
	changeInterval <- true
}

func workerB(changeInterval <-chan bool, wg *sync.WaitGroup) {
	defer wg.Done()
	interval := 20 * time.Second

	for i := 0; i < 10; i++ {
		fmt.Println("Hello World B")
		select {
		case <-changeInterval:
			fmt.Println("changing interval to 10s")
			interval = 10 * time.Second
		default:
		}
		time.Sleep(interval)
	}
	fmt.Println("B done")
}

func main() {
	var wg sync.WaitGroup
	changeInterval := make(chan bool, 1)

	wg.Add(2)
	go workerA(changeInterval, &wg)
	go workerB(changeInterval, &wg)

	wg.Wait()
	fmt.Println("Done")
}
