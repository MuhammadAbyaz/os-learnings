package virtualization

import (
	"os"
	"strconv"
	"sync"
)

var counter = 0
var loops int

func worker() {
	for i := 0; i < loops; i++ {
		counter++
	}
}

func ConcurrencyTest() {
	var wg sync.WaitGroup
	if len(os.Args) < 1 {
		os.Exit(1)
	}
	size, err := strconv.Atoi(os.Args[1])
	if err != nil {
		os.Exit(1)
	}
	loops = size
	wg.Add(2)
	go func() {
		defer wg.Done()
		worker()
	}()
	go func() {
		defer wg.Done()
		worker()
	}()
	wg.Wait()
	println("Final Counter:", counter)
}
