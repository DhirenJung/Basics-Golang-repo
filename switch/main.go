package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	fmt.Println("give a day input ")
	reader := bufio.NewReader(os.Stdin)
	day, _ := reader.ReadByte()
	switch day {
	case '1':
		fmt.Println("monday")
	case '2':
		fmt.Println("tuesday")
	case '3':
		fmt.Println("wednesday")
	default:
		fmt.Println("invalid day")
	}
	month := "fabrurary"
	switch month {
	case "january", "february", "march":
		fmt.Println("first quarter")
	case "april", "may", "june":
		fmt.Println("second quarter")
	default:
		fmt.Println("invalid month")

	}
	temprature := 30
	switch {
	case temprature > 30:
		fmt.Println("hot day")

	case temprature <= 30:
		fmt.Println("moderate day")
	default:
		fmt.Println("cold day")
	}
}
