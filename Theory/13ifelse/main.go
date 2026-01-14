package main

import "fmt"

func main() {
	loginCount := 23

	var result string

	if loginCount < 10{
		result = "regular user"
	}else if loginCount > 10{
		result = "watchout"
	}else{
		result = "exactly 10"
	}// brackets should at this position only. cannot be altered in other way, we ll get an error

	fmt.Println(result) //watchout

	if num:= 3;num < 10{ // we can define a variable and use in conditional like this.
		fmt.Println("less than 10")
	}else{
		fmt.Println("not less than 10")
	}
}