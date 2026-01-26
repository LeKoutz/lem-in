package parser

import (
	"os"
	"bufio"
	"lem-in/graph"
	"strings"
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
	
	var IsStart, IsEnd bool

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || (strings.HasPrefix(line, "#") && !strings.HasPrefix(line, "##")) {
			continue
		}

		if line == "##start" {
			IsStart = true
			continue
		}
		if line == "##end" {
			IsEnd = true
			continue
		}
