package main

import (
	"fmt"
	"net/url"
)

func main() {
	myurl := "https://www.example.com/path/to/resource?query=param#fragment"
	parsedURL, err := url.Parse(myurl)
	if err != nil {
		fmt.Println("Error parsing URL:", err)
		return
	}
	// now we can access different parts of the URL
	fmt.Println("Scheme:", parsedURL.Scheme)
	fmt.Println("Host:", parsedURL.Host)
	fmt.Println("Path:", parsedURL.Path)
	fmt.Println("Raw Query:", parsedURL.RawQuery)
	fmt.Println("Fragment:", parsedURL.Fragment)
	//modify url components
	parsedURL.Path = "/new/path"
	parsedURL.RawQuery = "username = dhiren"
	newURL := parsedURL.String()
	fmt.Println("new url is:", newURL)
}
