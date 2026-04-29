package main

import "fmt"

func modifyvaluebypointer(num *int) {
	*num = *num + 3
}

func main() {
	num := 23
	ptr := &num
	fmt.Println("address of pointer is ", ptr)
	fmt.Println("value of pointer is ", *ptr)
	value := 3
	modifyvaluebypointer(&value)
	fmt.Println("value after modification by pointer is :", value)
}
