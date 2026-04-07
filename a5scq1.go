package main

import (
	"fmt"
	"sync"
	"time"
)

const numWorkers = 5

func worker(id int, barrier chan bool, wg *sync.WaitGroup) {
	defer wg.Done()

	fmt.Printf("Worker %d: Starting work\n", id)
	time.Sleep(time.Duration(id*200) * time.Millisecond)

	fmt.Printf("Worker %d: Finished work, waiting at checkpoint\n", id)

	barrier <- true

	<-barrier

	fmt.Printf("Worker %d: Proceeding after checkpoint\n", id)
}

func main() {
	var wg sync.WaitGroup

	barrier := make(chan bool, numWorkers)

	for i := 1; i <= numWorkers; i++ {
		wg.Add(1)
		go worker(i, barrier, &wg)
	}

	for i := 0; i < numWorkers; i++ {
		<-barrier
	}
	fmt.Println("All workers have reached the checkpoint!")

	for i := 0; i < numWorkers; i++ {
		barrier <- true
	}

	wg.Wait()
	fmt.Println("Workshop task completed.")
}
