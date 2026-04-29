package main

import "fmt"

func main() {
	// mapping the student name with their grades
	studentgrade := make(map[string]int)
	studentgrade["dhiren"] = 43
	studentgrade["hari"] = 45
	fmt.Println("marks of dhiren is ", studentgrade["dhiren"])
	fmt.Println("mark of hari is :", studentgrade["hari"])
	studentgrade["dhiren"] = 100
	fmt.Println(" New marks of dhiren is ", studentgrade["dhiren"])
	delete(studentgrade, "dhiren")
	fmt.Println("marks of dhiren after deletion :", studentgrade["dhiren"])
	grades, exists := studentgrade["david"]
	fmt.Println("Grades of david", grades, "exists:", exists)
	for key, value := range studentgrade {
		fmt.Printf(" key is %s and grade is %d\n", key, value)
	}
	person := map[string]int{
		"sita":   67,
		"laxman": 78,
	}
	fmt.Println("person map :", person)

}
