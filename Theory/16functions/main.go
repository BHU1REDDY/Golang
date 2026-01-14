package main

import "fmt"

func main() {
	// we cannot define functions inside a function
	greeter()

	result := adder(3,4)

	fmt.Println(result)

	proResult := proAdder(2,4,5,5)

	fmt.Println(proResult)
}

func proAdder(values ... int)int{
	total:=0

	for _,value := range values{
		total+=value
	}
	return total
}


// can return two or more values like this
// func proAdder(values ... int)(int,string){
// 	total:=0

// 	for _,value := range values{
// 		total+=value
// 	}
// 	return total,"hi from proAdder"
// }

func adder(valOne int,valTwo int) int{
	return valOne + valTwo
}

func greeter() {
	fmt.Println("hello from greeter")
}