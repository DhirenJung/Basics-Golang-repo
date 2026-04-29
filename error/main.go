package main

import "fmt"

func divide(a, b float64) (float64, error) {
	if b == 0 {
		return 0, fmt.Errorf("cannot divide by zero")

	}
	return a / b, nil
}

func main() {
	fmt.Println("error handling gardai ho vai")
	result, err := divide(10, 0) // if we use _ instead ofdont need to write err code 
	// _is used to ignore the value 
	if err != nil {
		fmt.Println("Error:")
	}
	fmt.Println("Result:", result)

}
