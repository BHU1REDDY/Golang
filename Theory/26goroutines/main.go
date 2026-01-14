package main

//sync package provides functions and variables for synchronization

import (
	"fmt"
	"log"
	"net/http"
	"sync"
	"time"
)

/*
wg.Add(n)	Increases counter by n → means “we’re starting n goroutines”
wg.Done()	Decreases counter by 1 → means “one goroutine finished”
wg.Wait()	Blocks (waits) until counter reaches 0
*/

/*
To detect race conditions automatically in Go, run your program with:
go run -race main.go

It will print warnings like:
WARNING: DATA RACE

if two goroutines are accessing the same memory unsafely.
*/

var wg sync.WaitGroup //its like a counting semophore
var mut sync.Mutex

var signals = []string{"test"}


func main() {
	// go greeter("Hello")
	// greeter("world")	
	websites:= []string{
		"https://google.com",
		"https://fb.com",
		"https://github.com",
	}

	for _,website :=range(websites){
		//getEndPoint(website) //if we run without go routine it takes some what more time
		// if we use go routine without waitgroup then we cant see the output as our main function doesnt wait for the threads to report. it exits quickly. this is why we cant see output
		go getEndPoint(website)
		wg.Add(1)
	}
	wg.Wait()
}

func greeter(str string) {
	for i := 0; i < 6; i++ {
		time.Sleep(2*time.Second)
		fmt.Println(str)
	}
}

func getEndPoint(endPoint string){
	defer wg.Done()
	res , err := http.Get(endPoint)
	if err!=nil{
		log.Fatal(err)
	}
	mut.Lock()
	signals = append(signals, endPoint)
	mut.Unlock()
	/*as go routines is not managed by os, there is chance that multiple routines overwrite same memory space
	=> this is why we used lock here*/
	fmt.Println(res.StatusCode,"is the status code for:",endPoint)
}