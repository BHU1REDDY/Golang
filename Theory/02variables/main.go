package main

import "fmt"

// jwtToken := 320003 this is not allowed outside methods
// var jwtToken = 320003 or var jwtToken int = 320003 are the right ways

const LoginToken string = "abcde"
//**first letter of variable name is capital => it is PUBLIC, can be exported to other packages


func main() { 
	var username string = "bhuvan"
	fmt.Println(username)
	fmt.Printf("Variable is of type: %T \n",username) // \n - newline
	//%T is for type

	var isLoggedIn bool = false
	fmt.Printf("Variable is of type: %T \n",isLoggedIn)

	var smallint uint8 = 255
	fmt.Printf("Variable is of type: %T \n",smallint)

	var smallFloat float32 = 255.1233343223232323
	fmt.Println(smallFloat)
	fmt.Printf("Variable is of type: %T \n",smallint)

	//default values and some aliases
	var anotherVariable int
	fmt.Println(anotherVariable) // 0 will be the default value
	fmt.Printf("Variable is of type: %T \n",anotherVariable)

	//implicit way to declare variables
	var website = "www.bhuvan.in" // system assigns this variable as string
	fmt.Println(website)
	fmt.Printf("Variable is of type: %T \n",website)
	// website = 30  //ERROR we cannot do this as system already assigned website variable as string
	
	//no var style to declare and use variables
	numberOfUsers := 3000
	fmt.Println(numberOfUsers)
	fmt.Printf("Variable is of type: %T \n",numberOfUsers)

	name := "Bhuvan"
    age := 21

    fmt.Println("My name is", name, "and I am", age, "years old.")

}