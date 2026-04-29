package main

import (
	"fmt"
)

func main() {
	for i := 0; i < 5; i++ {
		fmt.Println("number is :", i)

	}
	x := 0
	for {
		fmt.Println("infinite loop")
		x++
		if x == 4 {
			break

		} else if x == 2 {
			continue //skip 2 from the output
		}
	}
	number := []int{1, 2, 3, 4, 5, 6}
	for index, value := range number { //range ley slices ko each element sanga pugxa
		fmt.Printf("index is %d and value is %d\n", index, value)
	}
	data := "dhiren"
	for index, char := range data {
		fmt.Printf("index is %d and char is %c\n", index, char)
	}
}
