package parser

import (
	"bufio"
	"os"
	"strconv"
	"strings"
	"errors"
	"lem-in/graph"
)


func ParseFile(filePath string) (*graph.Farm, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	farm := &graph.Farm{
		Rooms: make(map[string]*graph.Room),
	}
	var lines []string
	var IsStart, IsEnd bool

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		
		// Skip empty lines and comments (but not commands)
		if line == "" || (strings.HasPrefix(line, "#") && !strings.HasPrefix(line, "##")) {
			continue
		}

		// store original line for output
		lines = append(lines, line)

		// Handle Commands
		if line == "##start" {
			IsStart = true
			continue
		}
		if line == "##end" {
			IsEnd = true
			continue
		}

		// Parse Number of Ants (First non-comment line)
		if farm.Ants == 0 {
			ants, err := strconv.Atoi(line)
			if err != nil || ants <= 0 {
				return nil, errors.New("invalid number of ants")
			}
			farm.Ants = ants
			continue
		}
	}
}