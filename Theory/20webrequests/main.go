package main

import (
	"fmt"
	"io/ioutil"
	"net/http"
)

const url = "https://lco.dev"

func errChecker(err error){
	if err!=nil{
		panic(err)
	}
}

func main() {
	fmt.Println("LCO web request")

	response, err := http.Get(url)
	errChecker(err)

	fmt.Printf("response is of type: %T",response) //*http.response
	defer response.Body.Close()

	databytes,err := ioutil.ReadAll(response.Body) //response.Body is a stream.To actually read the webpage/data, you must pull bytes from response.Body.
	errChecker(err)
	content := string(databytes)
	fmt.Println(content)
}