package main

import (
	"fmt"
	"os"
)

func main() {
	// Check correct number of arguments
	if len(os.Args) != 3 {
		fmt.Println("Usage: go run . <inputfile><outputfile>")
		os.Exit(1)
	}

	inputFile := os.Args[1]
	outputFile := os.Args[2]

	// Read input file
	data, err := os.ReadFile(inputFile)
	if err != nil {
		fmt.Println("Error reading file:", err)
		os.Exit(1)
	}

	//  Convert file contents to string
	text := string(data)

	//Apply all transformations
	result := applyTransforms(text)

	// For now write the text as-is to output file
	err = os.WriteFile(outputFile, []byte(result), 0644)
	if err != nil {
		fmt.Println("Error writing file:", err)
		os.Exit(1)
	}

	fmt.Println("Output written to:", outputFile)
}
