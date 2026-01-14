package main

import "fmt"

func main() {
	// defer executes the line at the last within scope function
	// if multiple defer lines exist, then we execute in reverse order from top

	/*
		defer fmt.Println("hi")
		fmt.Println("world")
		output:
		world
		hi
	*/

	/*
		defer fmt.Println("one")
		defer fmt.Println("two")
		defer fmt.Println("three")
		fmt.Println("four")
		output:
		four
		three
		two
		one
	*/

	/*
	defer fmt.Println("one")
	defer fmt.Println("two")
	fmt.Println("hello")
	myDefer()
	output:
	hello
	4
	3
	2
	1
	0
	two
	*/
}

func myDefer() {
	for i := 0; i < 5; i++ {
		defer fmt.Println(i)
	}
}