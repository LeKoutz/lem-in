package main

import (
	"fmt"
	"lem-in/parser"
	"lem-in/solver"
	"os"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintf(os.Stderr, "Usage: go run . <filename>\n")
		return
	}
	// Parse data
	farm, lines, err := parser.ParseFile(os.Args[1])
	if err != nil {
		fmt.Fprintf(os.Stderr, "ERROR: invalid data format: %v\n", err)
		return
	}
	// Run solver
	bestPathSet, bestCounts := solver.LemInSolver(farm)
	if len(bestPathSet) == 0 {
		fmt.Fprint(os.Stderr, "ERROR: no paths found\n")
		return
	}
	// Print lines
	for _, line := range lines {
		fmt.Println(line)
	}
	fmt.Println()
	// Print solution
	solver.PrintPaths(bestPathSet, bestCounts)
}
