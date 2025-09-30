package main

import "fmt"

type Person struct {
	name string
	age int
}

func main() {
	a := 10
	b := a
	b = 20
	fmt.Println("a:", a)
	fmt.Println("b:", b)

	/*
		Di go behavior dari pada reference type tanpa pointer dia selalu membuat salinan baru
		sehingga ketika kita mengubah nilai dari variable yang di salin tidak akan mempengaruhi
		variable asalnya
	*/
	person1 := Person{name: "Rizki", age: 20}
	person2 := person1
	person2.name = "Bayu"
	fmt.Println("person1 name:", person1.name)
	fmt.Println("person2 name:", person2.name)
}