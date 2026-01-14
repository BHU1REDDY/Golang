package main

import (
	"fmt"
	"io"
	"io/ioutil"
	"os"
)

func main() {
	content := "this needs to be in the file"

	file,err := os.Create("./example.txt")

	checkNilError(err)

	len,err:=io.WriteString(file,content)

	checkNilError(err)

	fmt.Println(len)
	readFile("./example.txt")
	defer file.Close()
}

func checkNilError(err error){
	if err!=nil{
		panic(err)
	}
}


func readFile(filename string){
	databytes,err := ioutil.ReadFile(filename)
	checkNilError(err)
	fmt.Println("data:",databytes) // data: [116 104 105 115 32 110 101 101 100 115 32 116 111 32 98 101 32 105 110 32 116 104 101 32 102 105 108 101]
	fmt.Println("data:",string(databytes))//data: this needs to be in the file
}