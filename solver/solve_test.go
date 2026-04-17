package solver

import (
	// "lem-in/graph"
	"lem-in/parser"
	"testing"
)

func TestExample00(t *testing.T) {
	testFarm, _, err := parser.ParseFile("../examples/example00.txt")
	if err != nil {
		t.Fatalf("Failed to parse example00.txt: %v", err)
	}
	paths, counts := LemInSolver(testFarm)
	turns := CalculateTurnsForSet(paths, counts)
	expectedTurns := 6
	if turns > expectedTurns {
		t.Errorf("Should finish in less than %d turns, got %d turns", expectedTurns, turns)
	}
}

// Test Examples/example**.txt
func TestExample01(t *testing.T) {
	testFarm, _, err := parser.ParseFile("../examples/example01.txt")
	if err != nil {
		t.Fatalf("Failed to parse example01.txt: %v", err)
	}
	paths, counts := LemInSolver(testFarm)
	turns := CalculateTurnsForSet(paths, counts)
	expectedTurns := 8
	if turns > expectedTurns {
		t.Errorf("Should finish in less than %d turns, got %d turns", expectedTurns, turns)
	}
}

func TestExample02(t *testing.T) {
	testFarm, _, err := parser.ParseFile("../examples/example02.txt")
	if err != nil {
		t.Fatalf("Failed to parse example02.txt: %v", err)
	}
	paths, counts := LemInSolver(testFarm)
	turns := CalculateTurnsForSet(paths, counts)
	expectedTurns := 11
	if turns > expectedTurns {
		t.Errorf("Should finish in less than %d turns, got %d turns", expectedTurns, turns)
	}
}

func TestExample03(t *testing.T) {
	testFarm, _, err := parser.ParseFile("../examples/example03.txt")
	if err != nil {
		t.Fatalf("Failed to parse example03.txt: %v", err)
	}
	paths, counts := LemInSolver(testFarm)
	turns := CalculateTurnsForSet(paths, counts)
	expectedTurns := 6
	if turns > expectedTurns {
		t.Errorf("Should finish in less than %d turns, got %d turns", expectedTurns, turns)
	}
}

func TestExample04(t *testing.T) {
	testFarm, _, err := parser.ParseFile("../examples/example04.txt")
	if err != nil {
		t.Fatalf("Failed to parse example04.txt: %v", err)
	}
	paths, counts := LemInSolver(testFarm)
	turns := CalculateTurnsForSet(paths, counts)
	expectedTurns := 6
	if turns > expectedTurns {
		t.Errorf("Should finish in less than %d turns, got %d turns", expectedTurns, turns)
	}
}

func TestExample05(t *testing.T) {
	testFarm, _, err := parser.ParseFile("../examples/example05.txt")
	if err != nil {
		t.Fatalf("Failed to parse example05.txt: %v", err)
	}
	paths, counts := LemInSolver(testFarm)
	turns := CalculateTurnsForSet(paths, counts)
	expectedTurns := 8
	if turns > expectedTurns {
		t.Errorf("Should finish in less than %d turns, got %d turns", expectedTurns, turns)
	}
}
