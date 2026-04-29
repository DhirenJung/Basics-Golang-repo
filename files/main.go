package main

import (
	"fmt"
	"io"
	"io/ioutil"
	"os"
)

func main() {
	file, _ := os.Create("output.txt") //file create gareko
	defer file.Close()
	fmt.Println("file is created")
	content := " k xa solti khabar "
	bytes, err := io.WriteString(file, content) //file ma write garni method
	fmt.Println("byte return :", bytes)
	if err != nil {
		fmt.Println("Error writing to file:", err)
		return
	}
	/*file, _ = os.Open("output.txt")
	defer file.Close()
	buffer := make([]byte, 123)
	for {
		n, err := file.Read(buffer) //file read garni method
		if err != nil {
			fmt.Println("Error reading file:", err)
			return
		}

		if err == io.EOF {
			break
		}
		fmt.Println(string(buffer[:n]))

	}*/
	os.ReadFile("output.txt") //yo garey ni hunxa 
	byte, _ := ioutil.ReadFile("output.txt") //arko method read garna 
	fmt.Println("file content:", string(byte))
}
