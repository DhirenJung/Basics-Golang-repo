package main

import "fmt"

func simpleFunction() {
	fmt.Println("this is simple function")
}
func Sum(a, b int)  int {
	return a + b
}
func main() {
	simpleFunction()
	sum := Sum(5, 10)
	fmt.Printf("The sum is %d", sum)
}
