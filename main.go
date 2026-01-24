package main

import (
	"fmt"
	"os"
)

func main() {
	fmt.Println("Usage: go run . <filename>")
	return
}
    // parse data
    farm, lines, err := ParseFile(os.Args[1])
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
