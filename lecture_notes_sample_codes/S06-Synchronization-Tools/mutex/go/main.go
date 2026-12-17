package main

import (
	"fmt"
	"sync"
)

var counter int = 0

func inc(wg *sync.WaitGroup, lock *sync.Mutex) {
	defer wg.Done()
	for range 1000000 {
		lock.Lock()
		counter++
		lock.Unlock()
	}
}

func main() {
	var wg sync.WaitGroup
	var m sync.Mutex

	for range 2 {
		wg.Add(1)
		go inc(&wg, &m)
	}
	wg.Wait()
	fmt.Println(counter)
}
