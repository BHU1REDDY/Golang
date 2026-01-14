package main

import (
	"fmt"
	"sync"
)

func main() {
	fmt.Println("channels in golang - learncodeonline.in")

	myCh := make(chan int,2) // channel which sends data of type integer
	// by default a channel can hold only 1 data
	// we can do like this for multi data, myCh:= make(chan int,2) for two data
	wg := &sync.WaitGroup{}
	/*
	myCh <- 5
	fmt.Println(<-myCh) this will give an error as no routine is listening
	*/
	wg.Add(2)

	/*
	go func(ch <-chan int,wg *sync.WaitGroup){
	-> this means channel EXTRACTS ONLY or RECIEVE ONLY in this function
	-> in RECIEVE ONLY function we cannot close a channel 
	*/
	go func(ch chan int,wg *sync.WaitGroup){
		fmt.Println(<-myCh) // it flushes out one element
		val, isChannelOpen := <-myCh
		if isChannelOpen{
			fmt.Println(val)
		}else{
			fmt.Println(val)//output will be always zero when we try to extract from closed channel
		}
		wg.Done()
	}(myCh,wg)

	/*
	go func(ch chan<- int,wg *sync.WaitGroup){
	this means channel ONLY SENDS in this function 
	*/
	go func(ch chan int,wg *sync.WaitGroup){
		myCh <- 5
		myCh <- 6
		close(myCh)// closing channel
		wg.Done()
	}(myCh,wg)
	wg.Wait()
}