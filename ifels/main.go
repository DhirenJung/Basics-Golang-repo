package main

import "fmt"

func main() {
	x := 4
	if x > 5 {
		fmt.Println("x is greater than 5")
	} else {
		fmt.Println("x is less than 5")
	}
	z := 10
	if z > 10 {
		fmt.Println("z is greater than 10")
	} else if z == 10 {
		fmt.Println("z is equal to 10")
	} else {
		fmt.Println("z is less than 10")
	}
	y := 5
	if x > 3 && z > 8 || y > 2 {
		fmt.Println("k xa solti ")

	} else {
		fmt.Println("thik xa yr ")
	}
}
