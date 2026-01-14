package main

import (
	"fmt"
)

func main() {
	days := []string{"Sunday", "monday", "tuesday", "wednesday"}

	for i := 0; i < len(days); i++ {
		fmt.Println(days[i])
	}
	// this same loop can also be defined like this
	for i:=range days{
		fmt.Println(days[i])
	}

	for index,value := range days{
		fmt.Printf("index is :%v and value is %v",index,value)
	}

	rogueValue := 1

	for rogueValue < 10{ // similar to while loop in c++

		if rogueValue == 5{
			break
		}

		if rogueValue == 4{
			rogueValue++;
			continue
		}

		fmt.Println(rogueValue)
		rogueValue++;
	}

	//** there is no preincrement operator in Golang


}