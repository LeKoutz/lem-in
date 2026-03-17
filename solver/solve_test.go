package solver

import (
	"lem-in/graph"
	"lem-in/parser"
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

	FindDistances(testFarm)
	paths := FindPaths(testFarm)
	expectedPaths := [][]string{
		{"A", "B", "E"},
		{"A", "C", "D", "F", "G", "Z", "E"},
	}
	// Print Distances for debugging
	for _, path := range paths {
		for _, room := range path {
			t.Logf("Room: %v distance = %d", room.Name, room.DistanceFromStart)
		}
	}
	// Print paths for debugging
	t.Log("Found paths:")
	for i, path := range paths {
		pathNames := make([]string, len(path))
		for j, room := range path {
			pathNames[j] = room.Name
		}
		t.Logf("Path %d: %v", i+1, pathNames)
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

	FindDistances(testFarm)
	paths := FindPaths(testFarm)
	pathSets := FilterDisjointPaths(paths, len(testFarm.End.Neighbors))
	expectedPath1 := []*graph.Room{testFarm.Rooms["A"], testFarm.Rooms["B"], testFarm.Rooms["E"], testFarm.Rooms["F"], testFarm.Rooms["X"]}
	expectedPath2 := []*graph.Room{testFarm.Rooms["A"], testFarm.Rooms["C"], testFarm.Rooms["D"], testFarm.Rooms["F"], testFarm.Rooms["X"]}
	// Print paths for debugging
	t.Log("Found paths:")
	for i, path := range paths {
		pathNames := make([]string, len(path))
		for j, room := range path {
			pathNames[j] = room.Name
		}
		t.Logf("Path %d: %v", i+1, pathNames)
	}
	// Print path sets for debugging
	t.Log("Path sets:")
	for i, set := range pathSets {
		t.Logf("Set %d:", i+1)
		for j, path := range set {
			pathNames := make([]string, len(path))
			for k, room := range path {
				pathNames[k] = room.Name
			}
			t.Logf("  Path %d: %v", j+1, pathNames)
		}
	}
	// One pathSet should equal expectedPath1 and the other expectedPath2
	for _, set := range pathSets {
		for _, path := range set {
			for i, room := range path {
				if room.Name != expectedPath1[i].Name && room.Name != expectedPath2[i].Name {
					t.Error("Expected path not found in paths")
				}
			}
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

	// FindDistances(testFarm)
	paths := FindPaths(testFarm)
	pathSets := FilterDisjointPaths(paths, len(testFarm.End.Neighbors))
	expectedPathsNum := 9
	expectedPathSetNum := 7
	// Print paths for debugging
	t.Log("Found paths:")
	for i, path := range paths {
		pathNames := make([]string, len(path))
		for j, room := range path {
			pathNames[j] = room.Name
		}
		t.Logf("Path %d: %v", i+1, pathNames)
	}
	// Print path sets for debugging
	t.Log("Path sets:")
	for i, set := range pathSets {
		t.Logf("Set %d:", i+1)
		for j, path := range set {
			pathNames := make([]string, len(path))
			for k, room := range path {
				pathNames[k] = room.Name
			}
			t.Logf("  Path %d: %v", j+1, pathNames)
		}
	}
	if len(paths) != expectedPathsNum {
		t.Errorf("Expected %d paths, got %d paths", expectedPathsNum, len(paths))
	}
	if len(pathSets) != expectedPathSetNum {
		t.Errorf("Expected %d sets of disjoint paths, got %d", expectedPathSetNum, len(pathSets))
	}
}

// This test checks that the program does not find any unexpected errors if there is only 1 path from start to end
func TestSinglePath(t *testing.T) {
	testFarm := &graph.Farm{
		// Create a simple farm that looks like this:
		// A -- B -- C
		Rooms: map[string]*graph.Room{
			"A": {Name: "A"},
			"B": {Name: "B"},
			"C": {Name: "C"},
		},
	}
	testFarm.Start = testFarm.Rooms["A"]
	testFarm.End = testFarm.Rooms["C"]
	testFarm.Rooms["A"].Neighbors = []*graph.Room{testFarm.Rooms["B"]}
	testFarm.Rooms["B"].Neighbors = []*graph.Room{testFarm.Rooms["A"], testFarm.Rooms["C"]}
	testFarm.Rooms["C"].Neighbors = []*graph.Room{testFarm.Rooms["B"]}

	// FindDistances(testFarm)
	paths := FindPaths(testFarm)
	pathSets := FilterDisjointPaths(paths, len(testFarm.End.Neighbors))
	expectedPathsNum := 1
	expectedPathSetNum := 1
	// Print paths for debugging
	t.Log("Found paths:")
	for i, path := range paths {
		pathNames := make([]string, len(path))
		for j, room := range path {
			pathNames[j] = room.Name
		}
		t.Logf("Path %d: %v", i+1, pathNames)
	}
	// Print path sets for debugging
	t.Log("Path sets:")
	for i, set := range pathSets {
		t.Logf("Set %d:", i+1)
		for j, path := range set {
			pathNames := make([]string, len(path))
			for k, room := range path {
				pathNames[k] = room.Name
			}
			t.Logf("  Path %d: %v", j+1, pathNames)
		}
	}
	if len(paths) != expectedPathsNum {
		t.Errorf("Expected %d paths, got %d paths", expectedPathsNum, len(paths))
	}
	if len(pathSets) != expectedPathSetNum {
		t.Errorf("Expected %d sets of disjoint paths, got %d", expectedPathSetNum, len(pathSets))
	}
}

// Test Examples/example**.txt
func TestExample01(t *testing.T) {
	testFarm, _, err := parser.ParseFile("../Examples/example01.txt")
	if err != nil {
		t.Fatalf("Failed to parse example01.txt: %v", err)
	}
	FindDistances(testFarm)
	paths := FindPaths(testFarm)
	pathSets := FilterDisjointPaths(paths, len(testFarm.End.Neighbors))
	expectedPathsNum := 2
	expectedPathSetNum := 20
	// Print paths for debugging
	t.Log("Found paths:")
	for i, path := range paths {
		pathNames := make([]string, len(path))
		for j, room := range path {
			pathNames[j] = room.Name
		}
		t.Logf("Path %d: %v", i+1, pathNames)
	}
	// Print path sets for debugging
	t.Log("Path sets:")
	for i, set := range pathSets {
		t.Logf("Set %d:", i+1)
		for j, path := range set {
			pathNames := make([]string, len(path))
			for k, room := range path {
				pathNames[k] = room.Name
			}
			t.Logf("  Path %d: %v", j+1, pathNames)
		}
	}
	if len(paths) != expectedPathsNum {
		t.Errorf("Expected %d paths, got %d paths", expectedPathsNum, len(paths))
	}
	if len(pathSets) != expectedPathSetNum {
		t.Errorf("Expected %d sets of disjoint paths, got %d", expectedPathSetNum, len(pathSets))
	}
}

func TestExample02(t *testing.T) {
	testFarm, _, err := parser.ParseFile("../Examples/example02.txt")
	if err != nil {
		t.Fatalf("Failed to parse example02.txt: %v", err)
	}
	FindDistances(testFarm)
	paths := FindPaths(testFarm)
	pathSets := FilterDisjointPaths(paths, len(testFarm.End.Neighbors))
	expectedPathsNum := 20
	expectedPathSetNum := 20
	// Print paths for debugging
	t.Log("Found paths:")
	for i, path := range paths {
		pathNames := make([]string, len(path))
		for j, room := range path {
			pathNames[j] = room.Name
		}
		t.Logf("Path %d: %v", i+1, pathNames)
	}
	// Print path sets for debugging
	t.Log("Path sets:")
	for i, set := range pathSets {
		t.Logf("Set %d:", i+1)
		for j, path := range set {
			pathNames := make([]string, len(path))
			for k, room := range path {
				pathNames[k] = room.Name
			}
			t.Logf("  Path %d: %v", j+1, pathNames)
		}
	}
	if len(paths) != expectedPathsNum {
		t.Errorf("Expected %d paths, got %d paths", expectedPathsNum, len(paths))
	}
	if len(pathSets) != expectedPathSetNum {
		t.Errorf("Expected %d sets of disjoint paths, got %d", expectedPathSetNum, len(pathSets))
	}
}

func TestExample03(t *testing.T) {
	testFarm, _, err := parser.ParseFile("../Examples/example03.txt")
	if err != nil {
		t.Fatalf("Failed to parse example03.txt: %v", err)
	}
	FindDistances(testFarm)
	paths := FindPaths(testFarm)
	pathSets := FilterDisjointPaths(paths, len(testFarm.End.Neighbors))
	expectedPathsNum := 2
	expectedPathSetNum := 2
	// Print paths for debugging
	t.Log("Found paths:")
	for i, path := range paths {
		pathNames := make([]string, len(path))
		for j, room := range path {
			pathNames[j] = room.Name
		}
		t.Logf("Path %d: %v", i+1, pathNames)
	}
	// Print path sets for debugging
	t.Log("Path sets:")
	for i, set := range pathSets {
		t.Logf("Set %d:", i+1)
		for j, path := range set {
			pathNames := make([]string, len(path))
			for k, room := range path {
				pathNames[k] = room.Name
			}
			t.Logf("  Path %d: %v", j+1, pathNames)
		}
	}
	if len(paths) != expectedPathsNum {
		t.Errorf("Expected %d paths, got %d paths", expectedPathsNum, len(paths))
	}
	if len(pathSets) != expectedPathSetNum {
		t.Errorf("Expected %d sets of disjoint paths, got %d", expectedPathSetNum, len(pathSets))
	}
}

func TestExample04(t *testing.T) {
	testFarm, _, err := parser.ParseFile("../Examples/example04.txt")
	if err != nil {
		t.Fatalf("Failed to parse example04.txt: %v", err)
	}
	FindDistances(testFarm)
	paths := FindPaths(testFarm)
	pathSets := FilterDisjointPaths(paths, len(testFarm.End.Neighbors))
	expectedPathsNum := 2
	expectedPathSetNum := 2
	// Print paths for debugging
	t.Log("Found paths:")
	for i, path := range paths {
		pathNames := make([]string, len(path))
		for j, room := range path {
			pathNames[j] = room.Name
		}
		t.Logf("Path %d: %v", i+1, pathNames)
	}
	// Print path sets for debugging
	t.Log("Path sets:")
	for i, set := range pathSets {
		t.Logf("Set %d:", i+1)
		for j, path := range set {
			pathNames := make([]string, len(path))
			for k, room := range path {
				pathNames[k] = room.Name
			}
			t.Logf("  Path %d: %v", j+1, pathNames)
		}
	}
	if len(paths) != expectedPathsNum {
		t.Errorf("Expected %d paths, got %d paths", expectedPathsNum, len(paths))
	}
	if len(pathSets) != expectedPathSetNum {
		t.Errorf("Expected %d sets of disjoint paths, got %d", expectedPathSetNum, len(pathSets))
	}
}

func TestExample05(t *testing.T) {
	testFarm, _, err := parser.ParseFile("../Examples/example05.txt")
	if err != nil {
		t.Fatalf("Failed to parse example05.txt: %v", err)
	}
	FindDistances(testFarm)
	paths := FindPaths(testFarm)
	pathSets := FilterDisjointPaths(paths, len(testFarm.End.Neighbors))
	expectedPathsNum := 2
	expectedPathSetNum := 2
	// Print paths for debugging
	t.Log("Found paths:")
	for i, path := range paths {
		pathNames := make([]string, len(path))
		for j, room := range path {
			pathNames[j] = room.Name
		}
		t.Logf("Path %d: %v", i+1, pathNames)
	}
	// Print path sets for debugging
	t.Log("Path sets:")
	for i, set := range pathSets {
		t.Logf("Set %d:", i+1)
		for j, path := range set {
			pathNames := make([]string, len(path))
			for k, room := range path {
				pathNames[k] = room.Name
			}
			t.Logf("  Path %d: %v", j+1, pathNames)
		}
	}
	if len(paths) != expectedPathsNum {
		t.Errorf("Expected %d paths, got %d paths", expectedPathsNum, len(paths))
	}
	if len(pathSets) != expectedPathSetNum {
		t.Errorf("Expected %d sets of disjoint paths, got %d", expectedPathSetNum, len(pathSets))
	}
}

func TestExample06(t *testing.T) {
	testFarm, _, err := parser.ParseFile("../Examples/example06.txt")
	if err != nil {
		t.Fatalf("Failed to parse example06.txt: %v", err)
	}
	FindDistances(testFarm)
	paths := FindPaths(testFarm)
	pathSets := FilterDisjointPaths(paths, len(testFarm.End.Neighbors))
	expectedPathsNum := 2
	expectedPathSetNum := 2
	// Print paths for debugging
	t.Log("Found paths:")
	for i, path := range paths {
		pathNames := make([]string, len(path))
		for j, room := range path {
			pathNames[j] = room.Name
		}
		t.Logf("Path %d: %v", i+1, pathNames)
	}
	// Print path sets for debugging
	t.Log("Path sets:")
	for i, set := range pathSets {
		t.Logf("Set %d:", i+1)
		for j, path := range set {
			pathNames := make([]string, len(path))
			for k, room := range path {
				pathNames[k] = room.Name
			}
			t.Logf("  Path %d: %v", j+1, pathNames)
		}
	}
	if len(paths) != expectedPathsNum {
		t.Errorf("Expected %d paths, got %d paths", expectedPathsNum, len(paths))
	}
	if len(pathSets) != expectedPathSetNum {
		t.Errorf("Expected %d sets of disjoint paths, got %d", expectedPathSetNum, len(pathSets))
	}
}

func TestExample07(t *testing.T) {
	testFarm, _, err := parser.ParseFile("../Examples/example07.txt")
	if err != nil {
		t.Fatalf("Failed to parse example07.txt: %v", err)
	}
	FindDistances(testFarm)
	paths := FindPaths(testFarm)
	pathSets := FilterDisjointPaths(paths, len(testFarm.End.Neighbors))
	expectedPathsNum := 2
	expectedPathSetNum := 2
	// Print paths for debugging
	t.Log("Found paths:")
	for i, path := range paths {
		pathNames := make([]string, len(path))
		for j, room := range path {
			pathNames[j] = room.Name
		}
		t.Logf("Path %d: %v", i+1, pathNames)
	}
	// Print path sets for debugging
	t.Log("Path sets:")
	for i, set := range pathSets {
		t.Logf("Set %d:", i+1)
		for j, path := range set {
			pathNames := make([]string, len(path))
			for k, room := range path {
				pathNames[k] = room.Name
			}
			t.Logf("  Path %d: %v", j+1, pathNames)
		}
	}
	if len(paths) != expectedPathsNum {
		t.Errorf("Expected %d paths, got %d paths", expectedPathsNum, len(paths))
	}
	if len(pathSets) != expectedPathSetNum {
		t.Errorf("Expected %d sets of disjoint paths, got %d", expectedPathSetNum, len(pathSets))
	}
}
