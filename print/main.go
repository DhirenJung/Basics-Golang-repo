package main

import "fmt"

func main() {
	name := "Dhiren"
	age := 25
	height := 5.9
	fmt.Println("name:", name, "age:", age, "height:", height)
	fmt.Printf("age is %d\n", age)
	fmt.Printf("height is %.2f\n", height)
	fmt.Printf("Type of age is %T\n", age)
	fmt.Printf("name:%s age:%d height:%.2f", name, age, height)
}
