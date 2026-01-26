package parser

import (
	"os"
	"bufio"
	"lem-in/graph"
)

func ParseFile(filepath string) (*graph.Farm, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	farm := &graph.Farm{
		Rooms: make(map[string]*graph.Room),
	}
