package main

import "fmt"

func main() {
	var array [3]int
	array[0] = 23
	array[1] = 45
	fmt.Println(array)
	var name = [3]string{"ram", "hari", "krishna"}
	fmt.Println("name of the persons: ", name)

	fmt.Println("length of the array", len(array))
	fmt.Println("length of the name array", len(name))
	fmt.Println("accessing element at index 1:", name[1])
}
