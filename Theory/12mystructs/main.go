package main

import "fmt"

func main() {
	//go has no inheritance and parent child thing

	bhuvan := User{"Bhuvan", "bhuvan@gmail.com", true, 21}
	fmt.Println(bhuvan) //{Bhuvan bhuvan@gmail.com true 21}
	fmt.Printf("bhuvan details : %+v\n",bhuvan)//bhuvan details : {Name:Bhuvan Email:bhuvan@gmail.com Status:true Age:21
	fmt.Printf("Name : %v and email:%v",bhuvan.Name,bhuvan.Email)//Name : Bhuvan and email:bhuvan@gmail.com
}

type User struct { // observe that we are using Capital first letter for user to export globally.
	Name   string // even members also defined using capital first letter to publicly accessible
	Email  string
	Status bool
	Age    int
}
