package main

import (
	"fmt"
	"sort"
)

func main() {
	var fruitList = []string{"potato", "tomato"}
	fmt.Printf("type of fruitList is %T\n",fruitList)//type of fruitList is []string
	fmt.Println("length is:",len(fruitList)) //length is: 2

	fruitList = append(fruitList, "brinjal","ladiesfinger")
	fmt.Println(fruitList) //[potato tomato brinjal ladiesfinger]

	fruitList = append(fruitList[1:3]) //**right range is always not inclusive
	fmt.Println(fruitList) // [tomato brinjal]


	highScores := make([]int,4)

	highScores[0] = 6
	highScores[1] = 4
	highScores[2] = 3
	highScores[3] = 9

	fmt.Println(highScores) //[6 4 3 9]

	highScores = append(highScores, 8,2) //**
	fmt.Println(highScores) //[6 4 3 9 8 2]

	fmt.Println(sort.IntsAreSorted(highScores)) // false
	sort.Ints(highScores)
	fmt.Println(highScores) // [2 3 4 6 8 9]

	// how to remove a value from slices based on the index
	var courses = []string{"react","javascript","nodejs","python","c++"}
	fmt.Println(courses)

	var index int = 2
	courses = append(courses[:index],courses[index+1:]...)
	fmt.Println(courses)
}