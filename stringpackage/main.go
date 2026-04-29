package main

import (
	"fmt"
	"strings"
)

func main() {
	data := "apple,banana,cherry"
	parts := strings.Split(data, ",")
	fmt.Println("parts is :", parts)
	str := " one two three two two four five "
	count := strings.Count(str, "two")
	fmt.Println("count is :", count)
	str = " Hello World Hello Universe Hello "
	newstr := strings.TrimSpace(str)
	fmt.Println("newstr is :", newstr)
	newstr1 := "dhiren "
	newstr2 := "adhikari"
	join := strings.Join([]string{newstr1, newstr2}, "")
	fmt.Println("join is :", join)
}
