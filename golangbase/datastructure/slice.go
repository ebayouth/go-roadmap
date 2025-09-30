package main

import "fmt"

func main() {
	
	// Declare slice
	var myLuckyNumb []int
	myLuckyNumb = append(myLuckyNumb, 4)
	myLuckyNumb = append(myLuckyNumb, 2)
	myLuckyNumb = append(myLuckyNumb, 8)

	fmt.Println(myLuckyNumb)

	// Declare and Assign
	var myLuckyDay = []string{"Friday", "Sunday", "Thursday"}
	fmt.Println(myLuckyDay)

	// Literal slice
	myFruits := []string {"apple", "banana", "orange"}
	fmt.Println(myFruits)

	// OPERATION IN SLICE
	myLuckyNumb[0] = 10 // Modifying slice
	myLuckyNumb = append(myLuckyNumb, 6)
	fmt.Println(myLuckyNumb[0]) // Accesing slice
	fmt.Println(len(myLuckyNumb)) // Hitung paanjang slice
	fmt.Println(cap(myLuckyNumb)) // Hitung kapasitas slice
	fmt.Println(myLuckyNumb[0:2]) // Slicing slice
	fmt.Println(myLuckyNumb[:2]) // Slicing
	fmt.Println(myLuckyNumb[2:]) // Slicing
	fmt.Println(myLuckyNumb[:]) // Slicing
	fmt.Println(myLuckyNumb)

}