package main

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"net/http"
	"strings"
)

func Getrequest() {
	res, err := http.Get("https://jsonplaceholder.typicode.com/posts/1")
	if err != nil {
		fmt.Println("Error making GET request:", err)
		return
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		fmt.Println("error in the link :", res.Status)
	}
	/*bte, err := ioutil.ReadAll(res.Body)
	if err != nil {
		fmt.Println("Error reading response body:", err)
		return
	}
	fmt.Println(string(bte))*/
	var t todo
	err = json.NewDecoder(res.Body).Decode(&t)
	if err != nil {
		fmt.Println("Error decoding JSON:", err)
		return
	}
	fmt.Println("todo:", t)
}
func Postrequest() {
	to := todo{
		UserId: 1,
		Id:     1,
		Title:  "foo",
		Body:   "bar",
	}
	bt, err := json.Marshal(to)
	if err != nil {
		fmt.Println("Error marshaling JSON:", err)
		return
	}
	jsonreader := strings.NewReader(string(bt))
	res, _ := http.Post("https://jsonplaceholder.typicode.com/posts", "application/json", jsonreader)
	res.Body.Close()
	b1, _ := ioutil.ReadAll(res.Body)
	fmt.Println("response of post request:", string(b1))
}
func Updaterequest() {
	to := todo{
		UserId: 1,
		Id:     1,
		Title:  "foo",
		Body:   "bar",
	}
	bt, err := json.Marshal(to)
	if err != nil {
		fmt.Println("Error marshaling JSON:", err)
		return
	}

	jsonreader := strings.NewReader(string(bt))
	const url = "https://jsonplaceholder.typicode.com/posts/1"
	req, _ := http.NewRequest(http.MethodPut, url, jsonreader)
	req.Header.Set("Content-Type", "application/json")
	client := &http.Client{}
	res, _ := client.Do(req)
	res.Body.Close()
	b1, _ := ioutil.ReadAll(res.Body)
	fmt.Println("response of put request:", string(b1))

}

type todo struct {
	UserId int    `json:"userId"`
	Id     int    `json:"id"`
	Title  string `json:"title"`
	Body   string `json:"body"`
}

func main() {
	//Getrequest()
	//Postrequest()
	Updaterequest()

}
