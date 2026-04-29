package main

import (
	"encoding/json"
	"fmt"
)

type Person struct {
	Name    string `json:"name"`
	Age     int    `json:"age"`
	IsAdult bool   `json:"isadult"`
}

func main() {
	p1 := Person{
		Name:    "dhiren",
		Age:     25,
		IsAdult: true,
	}
	fmt.Println("Person Details:", p1)
	bte, err := json.Marshal(p1)
	if err != nil {
		fmt.Println("error is :", err)
		return
	}
	fmt.Println("JSON:", string(bte))
	// Unmarshal JSON back to struct
	var personData Person
	err = json.Unmarshal(bte, &personData)
	if err != nil {
		fmt.Println("error is :", err)
		return
	}
	fmt.Println("Unmarshaled Person:", personData)
}
