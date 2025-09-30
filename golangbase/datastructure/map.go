package main

import "fmt"

type PersonData map[string]string

func main(){
	
	// var personData map[string]string = map[string]string{
	// 	"name": "Rizki",
	// 	"age": "20",
	// }

	
	personData := PersonData{
		"name": "Rizki",
		"age": "20",
	}
	personData["status"] = "Single"
 
	fmt.Println(personData)
}