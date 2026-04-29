package main

import (
	"fmt"
	"time"
)

func main() {
	recenttime := time.Now()
	fmt.Println(" recent time is ", recenttime)
	fmt.Printf("data type of time is %T\n", recenttime)
	formattedtime := recenttime.Format("06-09-2006 15:04:05 Monday")
	fmt.Println("formatted time is ", formattedtime)
	layoutstr := "2006-01-23"
	datastr := "2024-06-15"
	parsedtime, _ := time.Parse(layoutstr, datastr)
	fmt.Println("parsed time is :", parsedtime)
}
