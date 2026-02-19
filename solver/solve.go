package solver	

import (
	"lem-in/graph"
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
			if neighbor.DistanceFromStart == -1 {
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

// AssignPaths assigns paths to ants based on the shortest time to complete the path.
// It follows the formula: time = path length + assigned ants on that path.
func AssignPaths(paths [][]*graph.Room, antsNum int) ([]*graph.Ant, []int) {
	if len(paths) == 0 || antsNum <= 0 {
		return nil, nil
	}
	// assignedAntsLog keeps track of how many ants are assigned to each path
	assignedAntsLog := make([]int, len(paths))
	var ants []*graph.Ant
	for i := 1; i <= antsNum; i++ {
		bestPathIndex := 0
		for j := 1; j < len(paths); j++ {
			if len(paths[j])+assignedAntsLog[j] < len(paths[bestPathIndex])+assignedAntsLog[bestPathIndex] {
				bestPathIndex = j
			}
		}
		assignedAntsLog[bestPathIndex]++
		ant := &graph.Ant{
			ID:   i,
			Path: paths[bestPathIndex],
		}
		ants = append(ants, ant)
	}
	return ants, assignedAntsLog
}
