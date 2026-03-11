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

// FindPaths finds all the paths from start to end using Depth-First Search (DFS) recursively
func FindPaths(farm *graph.Farm) [][]*graph.Room {
	var paths [][]*graph.Room
	visited := make(map[*graph.Room]bool) // Track visited rooms to avoid cycles

	if farm == nil || farm.Start == nil || farm.End == nil {
		return paths
	}

	// DFS takes a starting room and starts exploring all neighbors until it finds the targetRoom
	// It saves all the paths it finds in the paths variable.
	var dfs func(startingRoom, targetRoom *graph.Room, path []*graph.Room)
	dfs = func(startingRoom, targetRoom *graph.Room, path []*graph.Room) {
		path = append(path, startingRoom)
		visited[startingRoom] = true
		// If we find the target room, save the path
		if startingRoom == targetRoom {
			cp := make([]*graph.Room, len(path))
			copy(cp, path)
			paths = append(paths, cp)
		}
		// Explore all neighbors that are not already visited
		for _, neighbor := range startingRoom.Neighbors {
			if !visited[neighbor] {
				dfs(neighbor, targetRoom, path)
			}
		}
		visited[startingRoom] = false // unmark on backtrack
	}

	dfs(farm.Start, farm.End, nil)
	return paths
}
