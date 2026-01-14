package main

import "fmt"

func main() {
	fmt.Println("welcome to learn arrays")

	var fruitList[4] string

	fruitList[0] = "apple"
	fruitList[1] = "banana"
	fruitList[3] = "kiwi"

	fmt.Println(fruitList) //[apple banana  kiwi] observe that extra space is given 
	                       // between banana and kiwi
    
    fmt.Println(len(fruitList)) // 4

	var vegList = [3]string{"potato","tomato","mushroom"}

	fmt.Println(vegList) //[potato tomato mushroom]

}