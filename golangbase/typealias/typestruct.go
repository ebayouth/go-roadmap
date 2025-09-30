package main

import "fmt"

type Person struct {
	name string
	age  int
}

func main(){
	p1 := Person{name: "Alice", age: 30}

	// Anomymous struct
	var p2 struct {
		name string
		age  int
	}

	p2.name = "Bob"
	p2.age = 25

	fmt.Println(p1)
	fmt.Println(p2)
}