package main

import "fmt"

type Person struct {
	name string
	age  int
}

func setPerson(p *Person, name string, age int) {
	p.name = name
	p.age = age
}

func main() {

	p1 := Person{
		name: "Alice",
		age:  23,
	}
	setPerson(&p1, "Rizki", 24)
	fmt.Println(p1)

	p2 := &Person{name: "Jhon", age: 32}
	setPerson(p2, "Bayu", 25)
	fmt.Println(p2)

	var p3 Person = Person{name: "Jane", age: 34}
	setPerson(&p3, "Ahmad", 86)
	fmt.Println(p3)

}
