package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	fmt.Println("hello vai k ho tero nam ")
	reader := bufio.NewReader(os.Stdin)
	name, _ := reader.ReadString('\n')
	fmt.Println("la", name, "vai bachis")
}
