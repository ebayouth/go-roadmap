package main

import "fmt"

func fullName(firstname string, middlename string, lastname string) (string, string, string) {
	return firstname, middlename, lastname
}

func main()	{
	firstname, middlename, lastname := fullName("Rizki", "Muhammad", "Fauzi")
	fmt.Println("First Name:", firstname)
	fmt.Println("Middle Name:", middlename)
	fmt.Println("Last Name:", lastname)
	
}