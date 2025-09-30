package main

import "fmt"

type Math func(a, b int) int

func add(a, b int) int {
	return a + b
}

func sub(a, b int) int {
	return a - b
}

func main(){

	// Bentuk 1
	// with var
	var result1 Math = add
	fmt.Println(result1(3, 4))

	// With assign
	result2 := Math(sub)
	fmt.Println(result2(5, 2))

	// Bentuk 2
	var result3 = func(a, b int) int {
		return a * b
	}
	fmt.Println(result3(3, 4))

	result4 := func(a, b int) int {
		return a / b
	}
	fmt.Println(result4(10, 2))
	
	// Bentuk 3
	var result5 func(a, b int) int = func(a, b int) int {
		return a % b
	}
	fmt.Println(result5(10, 3))
	
}