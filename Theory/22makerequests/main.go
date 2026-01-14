package main

import (
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
)

func main() {

}

func HandleError(err error) {
	if err != nil {
		panic(err)
	}
}

func PerformGetRequest(url string) {
	response, err := http.Get(url)
	HandleError(err)
	defer response.Body.Close()

	fmt.Println("status code:", response.StatusCode)
	fmt.Println("content length:", response.ContentLength)

	content, _ := io.ReadAll(response.Body)
	fmt.Println(string(content))

	// its efficient to build string this way
	var responseString strings.Builder
	byteCount ,_ := responseString.Write(content)
	fmt.Println(byteCount)
	fmt.Println(responseString.String()) 
}

func PerformPostRequest(url string){

	// fake JSON payload
	requestBody := strings.NewReader(`
	    {
	       "coursename":"react",
		   "price":0,
		   "platform":"learnCodeOnline.in"
	    }
	`)
	//lets you read data from a string like it's a file/stream.

	response,err:= http.Post(url,"application/json",requestBody) //(url,payload_type,payload)
	//**payload should be stream not a string
	//**that is why we created a stream above
	HandleError(err)
	defer response.Body.Close()
	content,_:= io.ReadAll(response.Body)
	fmt.Println(string(content))
}

func PerformPostFromRequest(myurl string){
	//form data
	data := url.Values{}

	data.Add("firstname","bhuvan")
	data.Add("lastname","reddy")
	 
	response , err := http.PostForm(myurl,data)
	HandleError(err)
	defer response.Body.Close()

	content , _ := io.ReadAll(response.Body)
	fmt.Println(string(content))
}