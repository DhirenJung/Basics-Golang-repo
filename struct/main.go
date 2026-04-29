package main

import "fmt"

type person struct {
	firstname string
	lastname  string
	age       int
	rollno    int
	date      string
}
type contact struct {
	email string
	phone string
}
type address struct {
	city  string
	state string
}
type employee struct {
	employee_detail  person
	employee_contact contact
	employee_address address
}

func main() {
	var per person
	//fmt.Println("person is :", per)
	per.firstname = "dhiren"
	per.lastname = "adhikari"
	per.age = 25
	per.rollno = 101
	per.date = "2002-09-15"
	fmt.Println("detail of person:", per)
	//fmt.Printf("data type of person is :%T\n", per)
	//second method to create struct
	per1 := person{
		firstname: "hari",
		lastname:  "sharma",
		age:       23,
		rollno:    102,
		date:      "2001-05-20",
	}
	fmt.Println("detail of person 1:", per1)
	//with the help of new keyword
	var per2 = new(person)
	per2.firstname = "anisha"
	per2.lastname = "tiwari"
	per2.age = 22
	per2.rollno = 13
	per2.date = "2003-11-13"
	fmt.Println("detail of person 2:", per2)
	//fmt.Println("age of anisha:", per2.age)//specific data nikalna yesari usse garinxa
	employee1 := employee{
		employee_detail: person{
			firstname: "dhiren",
			lastname:  "chettri",
			age:       25,
			rollno:    13,
			date:      "2002-09-15",
		},
		employee_contact: contact{
			email: "dhiren@gmail.com",
			phone: "9845671230",
		},
		employee_address: address{
			city:  " bayarghari",
			state: "gandaki",
		},
	}
	fmt.Println("employee detail is :", employee1)
	fmt.Println("employee email is :", employee1.employee_contact.email)

}
