package main

import "fmt"

func main() {

	// Basic data types in Go
	var a int = 10
	var b float32 = 20.5
	var c string = "Hello, Go!"
	var d bool = true
	var e rune = 'G'
	var f byte = 'o'
	var g complex64 = 1 + 2i
	var h complex128 = 3 + 4i
	var i uintptr = 123456
	var j error = nil

	// Refrence data types in Go

	fmt.Printf("Integer: %d\n", a)
	fmt.Printf("Float: %.2f\n", b)
	fmt.Printf("String: %s\n", c)
	fmt.Printf("Boolean: %t\n", d)
}