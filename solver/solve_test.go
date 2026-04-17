package solver

import (
	// "lem-in/graph"
	"lem-in/parser"
	"testing"
)

// Test Examples/example**.txt
func TestExample01(t *testing.T) {
	testFarm, _, err := parser.ParseFile("../Examples/example01.txt")
	if err != nil {
		t.Fatalf("Failed to parse example01.txt: %v", err)
	}
	FindDistances(testFarm)
	paths := FindPaths(testFarm)
	pathSets := FilterDisjointPaths(paths, len(testFarm.End.Neighbors))
	expectedPathsNum := 9
	expectedPathSetNum := 3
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

func TestExample03(t *testing.T) {
	testFarm, _, err := parser.ParseFile("../Examples/example03.txt")
	if err != nil {
		t.Fatalf("Failed to parse example03.txt: %v", err)
	}
	FindDistances(testFarm)
	paths := FindPaths(testFarm)
	pathSets := FilterDisjointPaths(paths, len(testFarm.End.Neighbors))
	expectedPathsNum := 3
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

func TestExample04(t *testing.T) {
	testFarm, _, err := parser.ParseFile("../Examples/example04.txt")
	if err != nil {
		t.Fatalf("Failed to parse example04.txt: %v", err)
	}
	FindDistances(testFarm)
	paths := FindPaths(testFarm)
	pathSets := FilterDisjointPaths(paths, len(testFarm.End.Neighbors))
	expectedPathsNum := 6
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
	expectedPathsNum := 87
	expectedPathSetNum := 4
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
	expectedPathsNum := 6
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
	expectedPathsNum := 6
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
