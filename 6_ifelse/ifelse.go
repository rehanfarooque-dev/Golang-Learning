package main

import "fmt"

func main() {

	// age := 10

	// if age >= 18 {
	// 	fmt.Println("Person is an Adult")
	// } else {
	// 	fmt.Println("NOT ADULT")
	// }

	// age := 20

	// if age >= 18 {
	// 	fmt.Println("Person is an Adult")
	// } else if age >= 13 {
	// 	fmt.Println("Person is a Teenager")
	// } else {
	// 	fmt.Println("NOT ADULT")
	// }

	// var role = "admin"
	// var hasPermission = false

	// if role == "admin" && hasPermission {
	// 	fmt.Println("Access granted")
	// } else {
	// 	fmt.Println("Access denied")
	// }

	//we cab declare and initialize a variable in the if statement itself. The scope of this variable is limited to the if-else block.

	if age := 15; age >= 18 {
		fmt.Println("Person is an Adult", age)
	} else if age >= 13 {
		fmt.Println("Person is a Teenager", age)
	} else {
		fmt.Println("NOT ADULT")
	}

}
