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
        fmt.Println("Error parsing data:", err)
        return
    }
