package main

import (
	"fmt"
)

func main() {
	// Delaring an array of fixed size 5
	var myLuckyNumb [5]int
	myLuckyNumb[0] = 1
	myLuckyNumb[1] = 2
	myLuckyNumb[2] = 3
	myLuckyNumb[3] = 4
	myLuckyNumb[4] = 5

	fmt.Println(myLuckyNumb)

	// Declare and Assign
	var myLuckyDay = [3]string{"Friday", "Sunday", "Thursday"}
	fmt.Println(myLuckyDay)

	// Literal array
	myFruits := [3]string {"apple", "banana", "orange"}
	fmt.Println(myFruits)

}