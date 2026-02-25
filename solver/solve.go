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

/*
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
*/

// FindPaths finds all paths from start to end using a flow network approach and Edmond-Karp algorithm.
// It builds a flow graph from the farm and uses BFS to find augmenting paths until no more paths can be found.
// If paths of different lengths exist, BFS will find the shortest paths first, but it will continue to find longer paths as well until all paths are exhausted.
// It ignores paths that have common rooms, cyclic paths, and paths that do not lead to the end room.
func FindPaths(farm *graph.Farm) [][]*graph.Room {
	// Build the flow graph from the farm
	flowGraph := BuildFlowGraph(farm)
	var paths [][]*graph.Room

	for {
		parent := make(map[*graph.FlowNode]*graph.FlowEdge)
		queue := []*graph.FlowNode{flowGraph.Start}
		visited := map[*graph.FlowNode]bool{flowGraph.Start: true}

		found := false

		// BFS
		for len(queue) > 0 && !found {
			current := queue[0]
			queue = queue[1:]

			for _, edge := range current.Edges {
				if edge.Capacity > 0 && !visited[edge.To] {
					visited[edge.To] = true
					parent[edge.To] = edge
					queue = append(queue, edge.To)

					if edge.To == flowGraph.End {
						found = true
						break
					}
				}
			}
		}

		if !found {
			break
		}

		// Reconstruct path following edges from end to start
		var path []*graph.Room
		current := flowGraph.End

		for current != flowGraph.Start {
			path = append([]*graph.Room{current.Room}, path...)
			edge := parent[current]
			current = edge.Reverse.To
		}
		path = append([]*graph.Room{flowGraph.Start.Room}, path...)

		// Reduce capacity
		current = flowGraph.End
		for current != flowGraph.Start {
			edge := parent[current]
			edge.Capacity--
			edge.Reverse.Capacity++
			current = edge.Reverse.To
		}
		paths = append(paths, path)
	}
	return paths
}

// AddFlowEdge adds a directed edge with capacity 1 from 'from' to 'to' and a reverse edge with capacity 0 for the flow graph.
// Edges are not real links between rooms. They are "accounting tools"
func AddFlowEdge(from, to *graph.FlowNode) {
	forward := &graph.FlowEdge{
		To:       to,
		Capacity: 1,
	}
	backward := &graph.FlowEdge{
		To:       from,
		Capacity: 0,
	}
	forward.Reverse = backward
	backward.Reverse = forward

	from.Edges = append(from.Edges, forward)
	to.Edges = append(to.Edges, backward)
}

// BuildFlowGraph constructs a flow graph from the given farm.
// It creates flow nodes for each room and adds edges for each tunnel between rooms.
func BuildFlowGraph(farm *graph.Farm) *graph.FlowGraph {
	flowGraph := &graph.FlowGraph{
		Nodes: make(map[*graph.Room]*graph.FlowNode),
	}

	// Create flow nodes for each room
	for _, room := range farm.Rooms {
		flowGraph.Nodes[room] = &graph.FlowNode{
			Room:  room,
			Edges: []*graph.FlowEdge{},
		}
	}

	// Add edges for tunnels
	for _, room := range farm.Rooms {
		for _, neighbor := range room.Neighbors {
			AddFlowEdge(flowGraph.Nodes[room], flowGraph.Nodes[neighbor])
		}
	}

	flowGraph.Start = flowGraph.Nodes[farm.Start]
	flowGraph.End = flowGraph.Nodes[farm.End]

	return flowGraph
}
