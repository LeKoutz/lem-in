package solver	

import (
	"lem-in/graph"
)

// FindDistances finds the shortest distances from start to each room in the farm using BFS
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

	// Use DFS/backtracking from end to start following decreasing distances
	var dfs func(r *graph.Room, path []*graph.Room)
	dfs = func(r *graph.Room, path []*graph.Room) {
		// append current room
		path = append(path, r)
		if r == farm.Start {
			// reverse path to be start->...->end
			rev := make([]*graph.Room, len(path))
			for i, room := range path {
				rev[len(path)-1-i] = room
			}
			paths = append(paths, rev)
			return
		}
		for _, neighbor := range r.Neighbors {
			if neighbor.DistanceFromStart == r.DistanceFromStart-1 {
				dfs(neighbor, path)
			}
		}
	}

	dfs(farm.End, nil)
	return paths
}
