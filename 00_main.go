package main

import (
	"fmt"
	"log"
	"os"
)

func main() {
	if len(os.Args) != 3 {
		fmt.Println("Usage: go run . <input_file> <output_file>")
		return
	}

	inputFile := os.Args[1]
	outputFile := os.Args[2]

	content, err := os.ReadFile(inputFile)
	if err != nil {
		log.Fatal(err)
	}

	result := ProcessText(string(content))

	err = os.WriteFile(outputFile, []byte(result), 0644)
	if err != nil {
		log.Fatal(err)
	}
}