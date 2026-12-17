package main

import (
	"fmt"
	"sync"
	"time"
)

const cap int = 3

type monitor struct {
	buffer []int

	mut sync.Mutex

	notFull  *sync.Cond
	notEmpty *sync.Cond
}

func initMonitor() *monitor {
	m := monitor{buffer: make([]int, 0, cap)}
	m.notEmpty = sync.NewCond(&m.mut)
	m.notFull = sync.NewCond(&m.mut)
	return &m
}

func (m *monitor) produce(value int) {
	m.mut.Lock()
	defer m.mut.Unlock()

	for len(m.buffer) == cap {
		m.notFull.Wait()
	}
	m.buffer = append(m.buffer, value)
	m.notEmpty.Signal()

}
func (m *monitor) consumer() int {
	m.mut.Lock()
	defer m.mut.Unlock()

	for len(m.buffer) == 0 {
		m.notEmpty.Wait()
	}
	value := m.buffer[0]
	m.buffer = m.buffer[1:]
	m.notFull.Signal()

	return value
}

func main() {
	monitor := initMonitor()

	var wg sync.WaitGroup

	wg.Add(2)

	go func() {
		defer wg.Done()

		for i := 1; i <= 10; i++ {
			monitor.produce(i)
			time.Sleep(500 * time.Millisecond)
		}
	}()

	go func() {
		defer wg.Done()

		for i := 1; i <= 10; i++ {
			fmt.Printf("value returned: %d", monitor.consumer())
			time.Sleep(time.Second)
		}
	}()

	wg.Wait()

}
