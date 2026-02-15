package solver	

import (
	"lem-in/graph"
	"fmt"
	"strings"
)

// FindDistances calculates the distances from start to each room in the farm using Breadth-First Search (BFS).
// DistanceFromStart = -1 means unvisited, otherwise it holds the distance from the start room
func FindDistances(farm *graph.Farm) {
	// Set every room as unvisited
	for _, room := range farm.Rooms {
		room.DistanceFromStart = -1
	}
	// Create a queue
	var queue []*graph.Room
	// Start from the start room
	farm.Start.DistanceFromStart = 0
	queue = append(queue, farm.Start)
	// BFS loop
	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]
		for _, neighbor := range current.Neighbors {
			if neighbor.DistanceFromStart == -1 && !neighbor.Used {
				neighbor.DistanceFromStart = current.DistanceFromStart + 1
				queue = append(queue, neighbor)
			}
		}
	}
}

// FindPaths finds the shortest paths from start to end using the distances calculated by FindDistances
func FindPaths(farm *graph.Farm) [][]*graph.Room {
	var paths [][]*graph.Room

	if farm == nil || farm.Start == nil || farm.End == nil {
		return paths
	}

	// DFS takes a starting room and a target room and performs a depth-first search recursively
	// to find the shortest paths between them.
	// It saves all the paths it finds in the paths variable.
	var dfs func(startingRoom, targetRoom *graph.Room, path []*graph.Room)
	dfs = func(startingRoom, targetRoom *graph.Room, path []*graph.Room) {
		// Append current room
		path = append(path, startingRoom)
		if startingRoom == targetRoom {
			paths = append(paths, path)
			return
		}
		// Only explore neighbors that are one step further from the start
		for _, neighbor := range startingRoom.Neighbors {
			if neighbor.DistanceFromStart == startingRoom.DistanceFromStart+1 {
				dfs(neighbor, targetRoom, path)
			}
		}
	}

	dfs(farm.Start, farm.End, nil)
	return paths
}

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
                    ID: antID, 
                    Path: paths[i], 
                    Pos: 1,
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