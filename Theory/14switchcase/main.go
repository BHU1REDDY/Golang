package main

import (
	"fmt"
	"math/rand"
	"time"
)

func main() {
	fmt.Println("switch and case in golang")

	rand.Seed(time.Now().UnixNano())

	diceNumber := rand.Intn(6)+1

	switch diceNumber {
	case 1:
	    fmt.Println("it is 1");
	case 2: 
	    fmt.Println("it is 2");
	case 3: 
	    fmt.Println("it is 3");
	case 4: 
	    fmt.Println("it is 4");
	case 5: 
	    fmt.Println("it is 5");
	case 6: 
	    fmt.Println("it is 6");
	default: fmt.Println("out of range")	
	}
}