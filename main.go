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
	// Find all paths from start to end
	paths := solver.FindPaths(farm) 
	if len(paths) == 0 {
		fmt.Println("ERROR: No paths found")
		return
	}
	// Separate paths into disjoint pathsets
	disjointPaths := solver.FilterDisjointPaths(paths, len(farm.End.Neighbors))
	
	// Find the best pathset
	bestPathSet, bestCounts := solver.FindBestPathset(disjointPaths, farm.Ants)

	// Print lines
	for _, line := range lines {
		fmt.Println(line)
	}
	fmt.Println()
	// Print solution
	solver.PrintPaths(bestPathSet, bestCounts)
}

