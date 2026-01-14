package main

import (
	"fmt"
	"sync"
)

func main() {
	wg := &sync.WaitGroup{}

	var score = []int{0}
	mut := &sync.Mutex{}

	wg.Add(3)

	//Immediately Invoked Function Expression
	//means: Define this anonymous function and call it right now.
	go func(wg *sync.WaitGroup,mut *sync.Mutex){
		fmt.Println("One R")
		mut.Lock() // should write at every write operation
		score = append(score, 1)
		mut.Unlock()
		wg.Done()
	}(wg,mut)

	go func(wg *sync.WaitGroup,mut *sync.Mutex){
		fmt.Println("Two R")
		mut.Lock()
		score = append(score, 2)
		mut.Unlock()
		wg.Done()
	}(wg,mut)

	go func(wg *sync.WaitGroup,mut *sync.Mutex){
		fmt.Println("Three R")
		mut.Lock()
		score = append(score, 3)
		mut.Unlock()
		wg.Done()
	}(wg,mut)
	wg.Wait()
}