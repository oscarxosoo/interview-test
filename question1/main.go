package main

import (
	"fmt"
	"sync"
	"time"
)

func main() {
	fmt.Println("hello world")
	var wg sync.WaitGroup

	for i := 0; i < 4; i++ {
		wg.Add(1)
		go testfunc(&wg)
	}

	wg.Wait()
}

func testfunc(wg *sync.WaitGroup) {
	defer wg.Done()

	for i := 0; i < 10; i++ {
		fmt.Printf("%d hello world\n", i)
		time.Sleep(1 * time.Second)
	}
}
