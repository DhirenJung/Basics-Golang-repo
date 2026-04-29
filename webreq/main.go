package main

import (
	"fmt"
	"io/ioutil"
	"net/http"
)

func main() {
	fmt.Println("learning the web request")
	response, _ := http.Get("https://jsonplaceholder.typicode.com/posts/1")
	defer response.Body.Close()
	//fmt.Println("response is :", response)
	rest, err := ioutil.ReadAll(response.Body)
	if err != nil {
		fmt.Println("Error reading response body:", err)
		return
	}
	fmt.Println("Response body:", string(rest))
}
