package main

import "fmt"

func main() {
	fmt.Println("welcome to a class on pointers")

	var ptr *int
	fmt.Println("value of ptr is",ptr)//value of ptr is <nil>
	fmt.Println("value of ptr is",ptr)

	myNumber := 23

	var pntr = &myNumber

	fmt.Println("value :", pntr) //value : 0xc00000a088
	fmt.Println("value :", *pntr) //value : 23

	*pntr = *pntr+2
	fmt.Println("New value :", *pntr)
	*pntr = *pntr*2
	fmt.Println("New value :", *pntr)
}