package main

import (
	"fmt"
	"lem-in/graph"
	"lem-in/parser"
	"os"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Println("Usage: go run . <filename>")
		return
	}

	// parse data
	farm, lines, err := parser.ParseFile(os.Args[1])
	if err != nil {
		fmt.Println("ERROR: invalid data format:", err)
		return
	}

	// pathfinding
	paths := Solve(farm) // this will be called from a separate file (solver.go)
	if len(paths) == 0 {
		fmt.Println("ERROR: No paths found")
		return
	}

	// print lines
	for _, line := range lines {
		fmt.Println(line)
	}
	fmt.Println() // empty line
}

// Solve function to allow compilation
func Solve(farm *graph.Farm) [][]string {
	return [][]string{{"placeholder"}}
}
