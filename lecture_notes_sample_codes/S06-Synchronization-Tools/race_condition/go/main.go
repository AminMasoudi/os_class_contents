package main

import (
	"fmt"
	"sync"
)

var counter int = 0

func inc(wg *sync.WaitGroup) {
	defer wg.Done()
	for range 1000000 {
		counter++
	}
}

func main() {
	var wg sync.WaitGroup
	for range 2 {
		wg.Add(1)
		go inc(&wg)
	}
	wg.Wait()
	fmt.Println(counter)
}
