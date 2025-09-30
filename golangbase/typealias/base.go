package main

import "fmt"

type Age int
type Name string

func main() {

	var aliceAge Age = 30
	var aliceName Name = "Alice"

	fmt.Println(aliceAge)
	fmt.Println(aliceName)

	bobAge := Age(25)
	bobName := Name("Bob")

	fmt.Println(bobAge)
	fmt.Println(bobName)

}