package main

import "fmt"

func main() {
	number := []int{1, 2, 3, 4, 5, 6, 7}
	fmt.Println("slice of numbers:", number)
	fmt.Printf("data type of slice is :%T\n", number)
	number = append(number, 7, 5, 6, 8)
	names := []string{}
	fmt.Println("names:", names)
	numbers := make([]int, 4, 5)
	fmt.Println("numbers:", numbers)
	numbers = append(numbers, 4)
	fmt.Println("slices:", numbers)
	fmt.Println("length of slice:", len(numbers))
	fmt.Println("capacity of slice:", cap(number))
    numbers= append(numbers,10,11,12)
	
}
