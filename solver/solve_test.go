package solver

import (
	"lem-in/graph"
	"testing"
)

func TestFindDistances(t *testing.T) {
	testFarm := &graph.Farm{
		// Create a simple farm that looks like this:
		// A -- B
		// |    |
		// C -- D
		Rooms: map[string]*graph.Room{
			"A": {Name: "A"},
			"B": {Name: "B"},
			"C": {Name: "C"},
			"D": {Name: "D"},
		},
	}
	// Declare start and end rooms
	testFarm.Start = testFarm.Rooms["A"]
	testFarm.End = testFarm.Rooms["D"]
	// Connect rooms
	testFarm.Rooms["A"].Neighbors = []*graph.Room{testFarm.Rooms["B"], testFarm.Rooms["C"]}
	testFarm.Rooms["B"].Neighbors = []*graph.Room{testFarm.Rooms["A"], testFarm.Rooms["D"]}
	testFarm.Rooms["C"].Neighbors = []*graph.Room{testFarm.Rooms["A"], testFarm.Rooms["D"]}
	testFarm.Rooms["D"].Neighbors = []*graph.Room{testFarm.Rooms["B"], testFarm.Rooms["C"]}

	FindDistances(testFarm)

	// Check distances
	if testFarm.Rooms["A"].DistanceFromStart != 0 {
		t.Errorf("Expected distance from start for A to be 0, got %d", testFarm.Rooms["A"].DistanceFromStart)
	}
	if testFarm.Rooms["B"].DistanceFromStart != 1 {
		t.Errorf("Expected distance from start for B to be 1, got %d", testFarm.Rooms["B"].DistanceFromStart)
	}
	if testFarm.Rooms["C"].DistanceFromStart != 1 {
		t.Errorf("Expected distance from start for C to be 1, got %d", testFarm.Rooms["C"].DistanceFromStart)
	}
	if testFarm.Rooms["D"].DistanceFromStart != 2 {
		t.Errorf("Expected distance from start for D to be 2, got %d", testFarm.Rooms["D"].DistanceFromStart)
	}
}

func TestFindPaths(t *testing.T) {
	testFarm := &graph.Farm{
		// Create a simple farm that looks like this:
		// A -- B -- E
		// |    |
		// C -- D
		Rooms: map[string]*graph.Room{
			"A": {Name: "A"},
			"B": {Name: "B"},
			"C": {Name: "C"},
			"D": {Name: "D"},
			"E": {Name: "E"},
		},
	}

	// Connect rooms
	testFarm.Rooms["A"].Neighbors = []*graph.Room{testFarm.Rooms["B"], testFarm.Rooms["C"]}
	testFarm.Rooms["B"].Neighbors = []*graph.Room{testFarm.Rooms["A"], testFarm.Rooms["D"]}
	testFarm.Rooms["C"].Neighbors = []*graph.Room{testFarm.Rooms["A"], testFarm.Rooms["D"]}
	testFarm.Rooms["D"].Neighbors = []*graph.Room{testFarm.Rooms["B"], testFarm.Rooms["C"]}
	testFarm.Rooms["E"].Neighbors = []*graph.Room{testFarm.Rooms["B"]}

	tests := []struct {
		name          string
		start         string
		end           string
		expectedPaths [][]string
	}{
		{
			name:  "Test 1: A to D",
			start: "A",
			end:   "D",
			expectedPaths: [][]string{
				{"A", "B", "D"},
				{"A", "C", "D"},
			},
		},
		{
			name:  "Test 2: A to C",
			start: "A",
			end:   "C",
			expectedPaths: [][]string{
				{"A", "C"},
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			testFarm.Start = testFarm.Rooms[test.start]
			testFarm.End = testFarm.Rooms[test.end]
			FindDistances(testFarm)
			paths := FindPaths(testFarm)
			if len(paths) != len(test.expectedPaths) {
				t.Errorf("Expected %d paths, got %d", len(test.expectedPaths), len(paths))
			}
			for i, expectedPath := range test.expectedPaths {
				if len(paths[i]) != len(expectedPath) {
					t.Errorf("Expected path of length %d, got path of length %d", len(expectedPath), len(paths[i]))
				}
				for j, expectedRoom := range expectedPath {
					if paths[i][j].Name != expectedRoom {
						t.Errorf("Expected room %s in path %d at position %d, got room %s", expectedRoom, i, j, paths[i][j].Name)
					}
				}
			}
		})
	}
}

func TestAssignPaths(t *testing.T) {
	examplePaths := [][]*graph.Room{
		{{Name: "A"}, {Name: "B"}, {Name: "D"}},
		{{Name: "A"}, {Name: "C"}, {Name: "D"}},
	}
	tests := []struct {
		name     string
		antsNum  int
		expected []int
	}{
		{
			name:     "Test 1: 3 ants 2 paths",
			antsNum:  3,
			expected: []int{2, 1},
		},
		{
			name:     "Test 2: 4 ants 2 paths",
			antsNum:  4,
			expected: []int{2, 2},
		},
		{
			name:     "Test 3: 5 ants 2 paths",
			antsNum:  5,
			expected: []int{3, 2},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			ants, assignedAntsLog := AssignPaths(examplePaths, test.antsNum)
			if len(ants) != test.antsNum {
				t.Errorf("Expected %d ants, got %d", test.antsNum, len(ants))
			}
			for i, expectedCount := range test.expected {
				if assignedAntsLog[i] != expectedCount {
					t.Errorf("Expected %d ants assigned to path %d, got %d", expectedCount, i, assignedAntsLog[i])
				}
			}
		})
	}
}
