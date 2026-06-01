package main

import (
	"fmt"
	"os"
)

// this is the readfile function
func main() {
	if len(os.Args) != 3 {
		fmt.Println("Usage, go run . input.txt output.txt")
		return
	}

	inputFile := os.Args[1]
	outputFile := os.Args[2]
	// here read from input return byte and error
	data, err := os.ReadFile(inputFile)
	if err != nil {
		fmt.Println("Error message while reading the file", err)
		return
	}

	text := string(data)
	text = ProcessFile(text)

	// this write output on the screen
	err = os.WriteFile(outputFile, []byte(text+"\n"), 0644)
	if err != nil {
		fmt.Println("Error, message while writing the file", err)
		return
	}
	fmt.Println("SUCESSFUL, CHECK YOUR OUTPUT")

}
