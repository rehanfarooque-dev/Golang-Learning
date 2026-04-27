package main

import "fmt"

//for -> only construct for go in looping

func main() {

	//while loop
	// i := 1
	// for i <= 3 {
	// 	fmt.Println(i)
	// 	i = i + 1
	// }

	//infinite loop
	// for{
	// 	print("1")
	// }

	//classic for loop

	// for i := 0; i <= 3; i++ {

	// 	if i == 2 {
	// 		continue //skip the current iteration and move to the next iteration
	// 	}
	// 	fmt.Println(i)
	// }

	//go 1.22 range
	//for range -> used to iterate over arrays, slices, maps, strings, etc.

	for i := range 10 {
		fmt.Println(i)
	}
}
