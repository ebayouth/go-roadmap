package main

import (
	"fmt"
	"strings"
)

func filterWords(comment string) string {
	badWords := []string{"anjing", "babi", "bangsat", "kontol", "tai", "memek"}
	filtered := comment

	for _, word := range badWords {
		stars := strings.Repeat("*", len(word)) 
		filtered = strings.ReplaceAll(filtered, word, stars)
	}

	return filtered
}

func commentFunc(comment string) string {
	return filterWords(comment)
}

func main() {
	comment := "bagus banget memek kamu anjing, jangan bangsat atau kontol, tai juga"
	result := commentFunc(comment)
	fmt.Println(result)
}
