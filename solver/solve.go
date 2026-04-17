package solver

import (
	"fmt"
	"lem-in/graph"
	"strings"
)

// CalculateTurnsForSet calculates how many turns it would take for all ants to reach the end for a given pathSet
// and the counts calculated by DistributeAnts().
func CalculateTurnsForSet(paths [][]*graph.Room, counts []int) int {
	if len(paths) == 0 {
		return 0
	}
	maxTurns := 0
	for i, p := range paths {
		turns := len(p) + counts[i] - 2
		if turns > maxTurns {
			maxTurns = turns
		}
	}
	return maxTurns
}

// DistributeAnts takes a set of paths and the total number of ants, and distributes the ants across the paths
// in a way that minimizes the total number of turns needed for all ants to reach the end.
// Formula: Score = Length of path + ants on path. We always assign the next ant to the path with the lowest score.
func DistributeAnts(paths [][]*graph.Room, totalAnts int) []int {
	if len(paths) == 0 {
		return nil
	}
	counts := make([]int, len(paths))
	for i := 0; i < totalAnts; i++ {
		bestPath := 0
		for j := 1; j < len(paths); j++ {
			// Score = Length of path + ants on path
			if len(paths[j])+counts[j] < len(paths[bestPath])+counts[bestPath] {
				bestPath = j
			}
		}
		counts[bestPath]++
	}
	return counts
}

// PrintPaths prints the moves for each turn, showing which ants are moving on which paths.
func PrintPaths(paths [][]*graph.Room, counts []int) {
	var active []*graph.Ant
	antID := 1

	for {
		var moves []string
		// 1. Move existing ants forward
		for _, ant := range active {
			ant.Pos++
			moves = append(moves, fmt.Sprintf("L%d-%s", ant.ID, ant.Path[ant.Pos].Name))
		}

		// 2. Clear ants that finished
		var nextActive []*graph.Ant
		for _, ant := range active {
			if ant.Pos < len(ant.Path)-1 {
				nextActive = append(nextActive, ant)
			}
		}
		active = nextActive

		// 3. Send new ants
		for i, c := range counts {
			if c > 0 {
				newAnt := &graph.Ant{
					ID:   antID,
					Path: paths[i],
					Pos:  1,
				}
				moves = append(moves, fmt.Sprintf("L%d-%s", newAnt.ID, newAnt.Path[1].Name))
				// If the path is longer than just Start -> End, track it for the next turn
				if len(newAnt.Path) > 2 {
					active = append(active, newAnt)
				}
				counts[i]--
				antID++
			}
		}
		// If no moves were made this turn, everyone has arrived
		if len(moves) == 0 {
			break
		}
		fmt.Println(strings.Join(moves, " "))
	}
}
