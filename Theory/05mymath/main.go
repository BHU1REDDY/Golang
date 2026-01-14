package main

import (
	"fmt"
	"math/rand"
	"time"
)

func main() {
	fmt.Println("welcome to maths in golang")

	var mynumberone int = 2
	var mynumbertwo float64 = 4.5

	fmt.Println("the sum is:",mynumberone+int(mynumbertwo))
	//**it automatically converts mynumbertwo to int. we lose information

	//random number

	rand.Seed(3) // always gives unique random output
	rand.Seed(time.Now().UnixNano()) // now its true randomness
	fmt.Println(rand.Intn(5))// prints number which is in the range [0,n)

	
}