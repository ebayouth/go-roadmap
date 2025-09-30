package main 

import "fmt"

func add(a int, b int) int {
	return a + b
}

func sayHello(name string) string {
	return "Hello " + name
}

func main() {
	result := add(3, 4)
	fmt.Println("Result:", result)

	greeting := sayHello("Alice")
	fmt.Println("Hello Message:", greeting)
}