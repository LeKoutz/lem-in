package parser

import (
	"bufio"
	"errors"
	"lem-in/graph"
	"os"
	"strconv"
	"strings"
	"io"
)

func ParseFile(filePath string) (*graph.Farm, []string, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return nil, nil, err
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
				return nil, nil, errors.New("invalid number of ants")
			}
			farm.Ants = ants
			continue
		}

		// Parse Rooms and links
		if strings.Contains(line, "-") {
			// link
			parts := strings.Split(line, "-")
			if len(parts) != 2 {
				return nil, nil, errors.New("invalid link format")
			}
			room1, ok1 := farm.Rooms[parts[0]] // get first room
			room2, ok2 := farm.Rooms[parts[1]] // get second room
			if !ok1 || !ok2 {
				return nil, nil, errors.New("link references unknown room")
			}
			room1.Neighbors = append(room1.Neighbors, room2) // bidirectional link
			room2.Neighbors = append(room2.Neighbors, room1)
		} else {
			// room
			parts := strings.Fields(line)
			if len(parts) < 3 {
				return nil, nil, errors.New("invalid room format")
			}
			name := parts[0]
			if _, exists := farm.Rooms[name]; exists {
				return nil, nil, errors.New("duplicate room name: " + name)
			}
			room := &graph.Room{
				Name: name,
			}
			farm.Rooms[name] = room // add room to farm

			if IsStart {
				if farm.Start != nil {
					return nil, nil, errors.New("multiple start rooms defined")
				}
				farm.Start = room // set start room
				IsStart = false
			} else if IsEnd {
				if farm.End != nil {
					return nil, nil, errors.New("multiple end rooms defined")
				}
				farm.End = room // set end room
				IsEnd = false
			}
		}
	}
	// Final validations
	if err := scanner.Err(); err != nil {
		return nil, nil, err
	}
	if farm.Ants == 0 {
		return nil, nil, errors.New("number of ants not defined")
	}
	if farm.Start == nil {
		return nil, nil, errors.New("start room not defined")
	}
	if farm.End == nil {
		return nil, nil, errors.New("end room not defined")
	}
	return farm, lines, nil
}

// ValidateFile checks if the file at filepath is valid according to lem-in rules
// and tries to return a sanitized version of its contents.
func ValidateFile(filepath string) (string, error) {
	file, err := os.Open(filepath)
	if err != nil {
		return "", errors.New("Error: " + err.Error())
	}
	defer file.Close()
	bytes, err := io.ReadAll(file)
	if err != nil {
		return "", errors.New("Error: " + err.Error())
	}
	contents := strings.Split(string(bytes), "\n")
	var validFile string
	// Validate number of ants
	if ants, err := strconv.Atoi(contents[0]); err != nil || ants <= 0 {
		return "", errors.New("Error: invalid number of ants")
	} else {
		validFile += contents[0] + "\n"
	}
	// Validate links and rooms
	startCount, endCount := 0, 0
	for _, line := range contents[1:] {
		line = strings.TrimSpace(line)
		switch {
		case line == "":
			// skip empty lines
			continue
		case strings.HasPrefix(line, "#") && !strings.HasPrefix(line, "##start") && !strings.HasPrefix(line, "##end"):
			// skip comments
			continue
		case strings.HasPrefix(line, "##start") && startCount == 0:
			startCount++
			validFile += line + "\n"
		case strings.HasPrefix(line, "##end") && endCount == 0:
			endCount++
			validFile += line + "\n"
		case strings.Contains(line, "-"):
			// link
			parts := strings.Split(line, "-")
			if len(parts) != 2 {
				return "", errors.New("Error: invalid link format")
			} else {
				validFile += line + "\n"
			}
		default:
			// room
			parts := strings.Fields(line)
			if len(parts) < 3 {
				return "", errors.New("Error: invalid room format")
			}
			validFile += line + "\n"
		}
	}
	return validFile, nil
}
