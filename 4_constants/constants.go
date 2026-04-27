package main

import "fmt"

const age = 30

//name := "Rehan" // Error: syntax error: non-declaration statement outside function body

func main() {
	const name = "Rehan"

	//name = "Garima" // Error: cannot assign to name (name is a constant)

	//const age = 30

	const (
		port = 8080
		host = "localhost"
	)
	fmt.Println(name)
	fmt.Println(age)
	fmt.Println(port, host)

}
