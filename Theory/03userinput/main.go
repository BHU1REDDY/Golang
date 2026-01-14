package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	welcome := "welcome to userinput"
	fmt.Println(welcome)

	/*Two packages are being used here:
	bufio — stands for buffered I/O. It helps you read and write data efficiently by using an internal buffer.
	os — provides functions for dealing with the operating system, including reading input and writing output.
	
	os.Stdin is a built-in variable in the os package.
	It represents the standard input stream, i.e., the keyboard input when you type something in the terminal.
	So, when you pass os.Stdin as an argument, it means:
	"Hey, I want to read data from the keyboard input."

	bufio.NewReader() takes an input source (like a file or os.Stdin) and wraps it with a buffered reader.
	This allows you to:
	Read input efficiently (buffered, not byte-by-byte).
	Use helper methods like:
	ReadString('\n')
	ReadLine()
	ReadBytes()
	*/
	reader := bufio.NewReader(os.Stdin)
	fmt.Println("Enter the rating of our pizza:")

	// comma ok (or) error ok 
	
	input,_ := reader.ReadString('\n')
	/*
	In Go, _ is called the blank identifier.
	It means “I don’t care about this value — discard it.”
	*/
	fmt.Println("Thanks for rating,",input)
	fmt.Printf("Type of this rating is %T",input) // string is the type even though we entered a number

}