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