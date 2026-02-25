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

func TestFindPathsEqualPaths(t *testing.T) {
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

	// Connect rooms
	testFarm.Rooms["A"].Neighbors = []*graph.Room{testFarm.Rooms["B"], testFarm.Rooms["C"]}
	testFarm.Rooms["B"].Neighbors = []*graph.Room{testFarm.Rooms["A"], testFarm.Rooms["D"]}
	testFarm.Rooms["C"].Neighbors = []*graph.Room{testFarm.Rooms["A"], testFarm.Rooms["D"]}
	testFarm.Rooms["D"].Neighbors = []*graph.Room{testFarm.Rooms["B"], testFarm.Rooms["C"]}

	testFarm.Start = testFarm.Rooms["A"]
	testFarm.End = testFarm.Rooms["D"]

	paths := FindPaths(testFarm)
	expectedPaths := [][]string{
		{"A", "B", "D"},
		{"A", "C", "D"},
	}

	if len(paths) != len(expectedPaths) {
		t.Errorf("Expected %d paths, got %d", len(expectedPaths), len(paths))
	}

	for i, expectedPath := range expectedPaths {
		if len(paths[i]) != len(expectedPath) {
			t.Errorf("Expected path of length %d, got path of length %d", len(expectedPath), len(paths[i]))
		}
		for j, expectedRoom := range expectedPath {
			if paths[i][j].Name != expectedRoom {
				t.Errorf("Expected room %s in path %d at position %d, got room %s", expectedRoom, i, j, paths[i][j].Name)
			}
		}
	}
}

// This test checks that the algorithm can find paths of different lengths and not just shortest paths.
func TestFindPathsUnequalPaths(t *testing.T) {
	testFarm := &graph.Farm{
		// Create a simple farm that looks like this:
		// A -- B -- E -- Z
		// |    		  |
		// C -- D -- F -- G
		// Start A, End E
		Rooms: map[string]*graph.Room{
			"A": {Name: "A"},
			"B": {Name: "B"},
			"C": {Name: "C"},
			"D": {Name: "D"},
			"E": {Name: "E"},
			"F": {Name: "F"},
			"G": {Name: "G"},
			"Z": {Name: "Z"},
		},
	}

	// Connect rooms
	testFarm.Rooms["A"].Neighbors = []*graph.Room{testFarm.Rooms["B"], testFarm.Rooms["C"]}
	testFarm.Rooms["B"].Neighbors = []*graph.Room{testFarm.Rooms["A"], testFarm.Rooms["E"]}
	testFarm.Rooms["C"].Neighbors = []*graph.Room{testFarm.Rooms["A"], testFarm.Rooms["D"]}
	testFarm.Rooms["D"].Neighbors = []*graph.Room{testFarm.Rooms["C"], testFarm.Rooms["F"]}
	testFarm.Rooms["E"].Neighbors = []*graph.Room{testFarm.Rooms["B"], testFarm.Rooms["Z"]}
	testFarm.Rooms["F"].Neighbors = []*graph.Room{testFarm.Rooms["D"], testFarm.Rooms["G"]}
	testFarm.Rooms["G"].Neighbors = []*graph.Room{testFarm.Rooms["F"], testFarm.Rooms["Z"]}
	testFarm.Rooms["Z"].Neighbors = []*graph.Room{testFarm.Rooms["E"], testFarm.Rooms["G"]}

	testFarm.Start = testFarm.Rooms["A"]
	testFarm.End = testFarm.Rooms["E"]

	paths := FindPaths(testFarm)
	expectedPaths := [][]string{
		{"A", "B", "E"},
		{"A", "C", "D", "F", "G", "Z", "E"},
	}

	if len(paths) != len(expectedPaths) {
		t.Errorf("Expected %d paths, got %d", len(expectedPaths), len(paths))
	}

	for i, expectedPath := range expectedPaths {
		if len(paths[i]) != len(expectedPath) {
			t.Errorf("Expected path of length %d, got path of length %d", len(expectedPath), len(paths[i]))
		}
		for j, expectedRoom := range expectedPath {
			if paths[i][j].Name != expectedRoom {
				t.Errorf("Expected room %s in path %d at position %d, got room %s", expectedRoom, i, j, paths[i][j].Name)
			}
		}
	}
}

// This test checks that the algorithm does not find more paths if there is a bottleneck that only allows one path to be used at a time.
func TestFindPathsWithBottleneck(t *testing.T) {
	testFarm := &graph.Farm{
		// Create a simple farm that looks like this:
		//   B -- E
		//  /      \
		// A 		F -- X
		//  \      /
		//   C -- D
		Rooms: map[string]*graph.Room{
			"A": {Name: "A"},
			"B": {Name: "B"},
			"C": {Name: "C"},
			"D": {Name: "D"},
			"E": {Name: "E"},
			"F": {Name: "F"},
			"X": {Name: "X"},
		},
	}

	// Connect rooms
	testFarm.Rooms["A"].Neighbors = []*graph.Room{testFarm.Rooms["B"], testFarm.Rooms["C"]}
	testFarm.Rooms["B"].Neighbors = []*graph.Room{testFarm.Rooms["A"], testFarm.Rooms["E"]}
	testFarm.Rooms["C"].Neighbors = []*graph.Room{testFarm.Rooms["A"], testFarm.Rooms["D"]}
	testFarm.Rooms["D"].Neighbors = []*graph.Room{testFarm.Rooms["C"], testFarm.Rooms["F"]}
	testFarm.Rooms["E"].Neighbors = []*graph.Room{testFarm.Rooms["B"], testFarm.Rooms["F"]}
	testFarm.Rooms["F"].Neighbors = []*graph.Room{testFarm.Rooms["D"], testFarm.Rooms["E"], testFarm.Rooms["X"]}
	testFarm.Rooms["X"].Neighbors = []*graph.Room{testFarm.Rooms["F"]}

	testFarm.Start = testFarm.Rooms["A"]
	testFarm.End = testFarm.Rooms["X"]

	paths := FindPaths(testFarm)
	expectedPath1 := []string{"A", "B", "E", "F", "X"}
	expectedPath2 := []string{"A", "C", "D", "F", "X"}
	pathIsValid := false
	if len(paths) != 1 {
		t.Errorf("Expected 1 path due to bottleneck on room F, got %d paths", len(paths))
	}
	for _, path := range paths {
		pathNames := make([]string, len(path))
		for i, room := range path {
			pathNames[i] = room.Name
		}
		for i, expectedRoom := range expectedPath1 {
			if pathNames[i] != expectedRoom {
				break
			}
			if i == len(expectedPath1)-1 {
				pathIsValid = true
			}
		}
		for i, expectedRoom := range expectedPath2 {
			if pathNames[i] != expectedRoom {
				break
			}
			if i == len(expectedPath2)-1 {
				pathIsValid = true
			}
		}
		if !pathIsValid {
			t.Errorf("Expected path to be either %v or %v, got %v", expectedPath1, expectedPath2, pathNames)
		}
	}
}

// This test checks that the algorithm can find all valid paths even if it first finds a path that blocks other valid paths.
// It requires backtracking to find all paths and not just the first one it finds.
func TestFindPathsWithBacktrack(t *testing.T) {
	testFarm := &graph.Farm{
		// Create a farm that looks like this:
		//   B ---- -- E
		//  /       \	\
		// A --	F -- X - Z
		//  \       /	/
		//   C ---- -- D
		// In this case, if we first find the path A-B-X-Z or A-C-X-Z, then we won't be able to find paths A-B-E-Z, A-C-D-Z, A-F-X-Z which are all valid paths.
		Rooms: map[string]*graph.Room{
			"A": {Name: "A"},
			"B": {Name: "B"},
			"C": {Name: "C"},
			"D": {Name: "D"},
			"E": {Name: "E"},
			"F": {Name: "F"},
			"X": {Name: "X"},
			"Z": {Name: "Z"},
		},
	}

	// Connect rooms
	testFarm.Rooms["A"].Neighbors = []*graph.Room{testFarm.Rooms["B"], testFarm.Rooms["C"], testFarm.Rooms["F"]}
	testFarm.Rooms["B"].Neighbors = []*graph.Room{testFarm.Rooms["A"], testFarm.Rooms["E"], testFarm.Rooms["X"]}
	testFarm.Rooms["C"].Neighbors = []*graph.Room{testFarm.Rooms["A"], testFarm.Rooms["D"], testFarm.Rooms["X"]}
	testFarm.Rooms["D"].Neighbors = []*graph.Room{testFarm.Rooms["C"], testFarm.Rooms["Z"]}
	testFarm.Rooms["E"].Neighbors = []*graph.Room{testFarm.Rooms["B"], testFarm.Rooms["Z"]}
	testFarm.Rooms["F"].Neighbors = []*graph.Room{testFarm.Rooms["A"], testFarm.Rooms["X"]}
	testFarm.Rooms["X"].Neighbors = []*graph.Room{testFarm.Rooms["B"], testFarm.Rooms["C"], testFarm.Rooms["F"], testFarm.Rooms["Z"]}
	testFarm.Rooms["Z"].Neighbors = []*graph.Room{testFarm.Rooms["D"], testFarm.Rooms["E"], testFarm.Rooms["X"]}

	testFarm.Start = testFarm.Rooms["A"]
	testFarm.End = testFarm.Rooms["Z"]

	FindDistances(testFarm)
	paths := FindPaths(testFarm)
	expectedPaths := [][]string{
		{"A", "B", "E", "Z"},
		{"A", "C", "D", "Z"},
		{"A", "F", "X", "Z"},
	}
	if len(paths) != len(expectedPaths) {
		t.Errorf("Expected %d paths, got %d paths", len(expectedPaths), len(paths))
	}
	for _, expectedPath := range expectedPaths {
		pathIsValid := false
		for _, path := range paths {
			pathNames := make([]string, len(path))
			for i, room := range path {
				pathNames[i] = room.Name
			}
			for i, expectedRoom := range expectedPath {
				if pathNames[i] != expectedRoom {
					break
				}
				if i == len(expectedPath)-1 {
					pathIsValid = true
				}
			}
		}
		if !pathIsValid {
			t.Errorf("Expected path %v not found in paths %v", expectedPath, paths)
		}
	}
}
