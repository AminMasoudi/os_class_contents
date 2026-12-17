package main

import (
	"fmt"
	"sync"
	"time"
)

func task(id int, wg *sync.WaitGroup, sem chan int) {
	defer wg.Done()
	sem <- 1
	fmt.Printf("Thread %d entered\n", id)
	time.Sleep(2 * time.Second)
	fmt.Printf("Thread %d leaving\n", id)
	<-sem
}

func main() {

	semaphore := make(chan int, 2)

	var wg sync.WaitGroup
	for i := range 5 {
		wg.Add(1)
		go task(i+1, &wg, semaphore)
	}
	wg.Wait()

}
