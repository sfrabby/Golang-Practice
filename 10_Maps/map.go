package main

import "fmt"

func main() {

	m := make(map[string]string)

	//seting an element
	m["Name"] = "Golang"
	m["area"] = "Area"

	fmt.Println(m["Name"])

}
