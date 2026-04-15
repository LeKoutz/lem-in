package main

import (
	"fmt"
	"lem-in/parser"
	"lem-in/solver"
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
	// Max flow logic
	bestPathSet, bestCounts := solver.FindPathsMaxFlow(farm)
	if len(bestPathSet) == 0 {
		fmt.Fprint(os.Stderr, "ERROR: no paths found")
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
