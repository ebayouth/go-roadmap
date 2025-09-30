package main

import (
  "fmt"
  "time"
)

func hello() {
  fmt.Println("Hello from goroutine")
}

func main() {
  go hello() 
  fmt.Println("Hello from main")
  time.Sleep(time.Second) 
}
