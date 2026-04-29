package main

import (
	"fmt"
	"strconv"
)

func main() {
	//int to float
	var num int = 10
	fmt.Println("value of num is :", num)
	fmt.Printf("type of num is %T\n", num)
	var data float64 = float64(num)
	data = data + 0.99
	fmt.Println("value of data is :", data)
	fmt.Printf("type of data is %T\n", data)
	//int to string
	num = 123
	str := strconv.Itoa(num)
	fmt.Println("the string is :", str)
	fmt.Printf("type of data is %T\n", str)

	//string to int
	number_string := "124"
	number_int, _ := strconv.Atoi(number_string)
	number_int = number_int + 1
	fmt.Println("the integer is :", number_int)
	fmt.Printf("type of data is %T\n", number_int)

	//string to float

	num_string := "12.34"
	num_float, _ := strconv.ParseFloat(num_string, 32)
	fmt.Println("the float is :", num_float)
	fmt.Printf("type of data is %T\n", num_float)
	var dat float64 = 23.45
	var nud int = int(dat)
	fmt.Println("the integer is :", nud)
	fmt.Printf("type of data is %T\n", nud)	
}
