package main

import "fmt"

func main() {

	var array [4]int
	array[3] = 5
	fmt.Println(array)

	num := [5]int{1, 2, 3, 4, 5}
	fmt.Println(num)

	//array
	aa := [2][2]int{{25, 30}, {35, 40}}
	fmt.Println(aa)

}
