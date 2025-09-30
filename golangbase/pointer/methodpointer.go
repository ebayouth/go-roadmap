package main

import "fmt"

type Person struct{
	name string
	age int
}

func (p *Person) setName (name string){
	p.name = name
}

func (p *Person) setAge (age int){
	p.age = age
}

func main(){

	p1 := &Person{name:"Rizki", age:23}
	p1.setName("Bayu")

	fmt.Println(p1)
}