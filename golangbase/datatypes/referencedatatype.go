package main

import "fmt"

type Person struct {
	name string
	age int
}

func main(){
	
	var p1 Person = Person{name: "Alice", age: 30}

	fmt.Println("Person Name:", p1.name)
	fmt.Println("Person Age:", p1.age)
}