package main

import "fmt"

func main() {
	startcoun(10)
}
func startcoun(n int) {
	if n > 5 {
		fmt.Println(n)
		startcoun(n - 1)
	}

}
