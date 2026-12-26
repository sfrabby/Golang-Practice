package main

import (
	"fmt"
	"time"
)

func main() {
	// age := 30

	// switch age {
	// case age == 21 : fmt.Println("elegible to marrige")
	// case age >25 : fmt.Println("you are expire")
	// case age<15 : fmt.Println("teenager")
	// default : fmt.Println(age)

	// }

	switch time.Now().Weekday() {
	case time.Wednesday, time.Friday:
		fmt.Println("ghuro")
	default:
		fmt.Println("kaj koro")
	}

}
