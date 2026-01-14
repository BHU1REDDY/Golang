package main

import (
	"fmt"
	"net/url"
)

const myurl string = "https://lco.dev:3000/learn?course=react&paymentId=rwusfgsufgs"

func main() {
	fmt.Println(myurl)

	result,_ := url.Parse(myurl)
	fmt.Println(result.Scheme)//https
	fmt.Println(result.Host)//lco.dev:3000
	fmt.Println(result.Port())//3000
	fmt.Println(result.Path)///learn
	fmt.Println(result.RawQuery)//course=react&paymentId=rwusfgsufgs

	qparams := result.Query()

	fmt.Printf("the type :%T\n",qparams)//the type :url.Values[]

	fmt.Println(qparams["course"])//[react]

	for _,val:= range qparams{
		fmt.Println("param is",val)
	}

	partsOfUrl := &url.URL{
		Scheme: "https",
		Host: "lco.dev",
		Path: "/tutcss",
		RawPath: "user=bhuvan",
	} // partsOfUrl is a pointer it has address of URL struct

	anotherURL := partsOfUrl.String() // .String is a method attached to URL struct
	fmt.Println(anotherURL) //https://lco.dev/tutcss

}