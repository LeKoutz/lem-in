package solver

import (
	"fmt"
	"lem-in/graph"
	"strings"
	"math"
)

// FindPathsMaxFlow is the main lem-in solver function.
// It builds the flow graph from the farm. It uses BFS to find a path in the flow graph.
// When a path is found, it pushes flow through that path (augmenting it) and then extracts the current set of paths from the residual graph.
// After extraction, it evaluates the number of turns required for the current set to move all ants and keeps track of the best set of paths found so far.
// It stops when no more paths can be found and returns the set of paths that yields the minimum number of turns.
func FindPathsMaxFlow(farm *graph.Farm) ([][]*graph.Room, []int) {
	// Build the flow graph from the farm
	flowGraph := BuildFlowGraph(farm)
	var bestPaths [][]*graph.Room
	bestTurns := math.MaxInt
	var bestCounts []int
	for {
		parent := make(map[*graph.FlowNode]*graph.FlowEdge)
		queue := []*graph.FlowNode{flowGraph.Start}
		visited := map[*graph.FlowNode]bool{flowGraph.Start: true}
		found := false
		// BFS to find a path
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
		// Augment the path (push flow)
		for node := flowGraph.End; node != flowGraph.Start; {
			edge := parent[node]
			AugmentFlow(edge)
			node = edge.Reverse.To
		}
		// Extract paths from the residual graph after augmentation
		currentPaths := ExtractPaths(flowGraph)
		// Evaluate
		counts := DistributeAnts(currentPaths, farm.Ants)
		turns := CalculateTurnsForSet(currentPaths, counts)
		if turns < bestTurns {
			bestTurns = turns
			bestPaths = currentPaths
			bestCounts = counts
		}
	}
	return bestPaths, bestCounts
}

// BuildFlowGraph constructs a flow graph from the given farm.
// It creates flow nodes for each room and adds edges for each tunnel between rooms.
// Each room is split into an "in" node and an "out" node to allow for flow control through the room.
func BuildFlowGraph(farm *graph.Farm) *graph.FlowGraph {
	flowGraph := &graph.FlowGraph{
		InNode:  make(map[*graph.Room]*graph.FlowNode),
		OutNode: make(map[*graph.Room]*graph.FlowNode),
	}
	// Create In and Out nodes for each room and connect them
	for _, room := range farm.Rooms {
		in := &graph.FlowNode{
			Room: room, 
			Edges: []*graph.FlowEdge{},
		}
		out := &graph.FlowNode{
			Room: room,
			Edges: []*graph.FlowEdge{},
		}
		flowGraph.InNode[room] = in
		flowGraph.OutNode[room] = out
		AddFlowEdge(flowGraph.InNode[room], flowGraph.OutNode[room])
	}
	// Helper struct and map to track checked pairs of rooms to avoid adding duplicate edges
	type pair struct {
		a, b *graph.Room
	}
	var checked = make(map[pair]bool)
	// Connect the out node of each room to the in node of its neighbors
	for _, room := range farm.Rooms {
		for _, neighbor := range room.Neighbors {
			if checked[pair{room, neighbor}] || checked[pair{neighbor, room}] {
				continue
			}
			// Mark this pair as checked to avoid adding duplicate edges
			checked[pair{room, neighbor}] = true
			checked[pair{neighbor, room}] = true
			AddFlowEdge(flowGraph.OutNode[room], flowGraph.InNode[neighbor])
			AddFlowEdge(flowGraph.OutNode[neighbor], flowGraph.InNode[room])
		}
	}
	// Set the start and end nodes in the flow graph
	flowGraph.Start = flowGraph.OutNode[farm.Start]
	flowGraph.End = flowGraph.InNode[farm.End]
	return flowGraph
}

// AddFlowEdge adds a directed edge from 'from' to 'to' with capacity 1 and a reverse edge with capacity 0.
func AddFlowEdge(from, to *graph.FlowNode) {
	forward := &graph.FlowEdge{
		To:       to,
		Capacity: 1,
	}
	backward := &graph.FlowEdge{
		To:       from,
		Capacity: 0,
		IsReverse: true,
	}
	forward.Reverse = backward
	backward.Reverse = forward

	from.Edges = append(from.Edges, forward)
	to.Edges = append(to.Edges, backward)
}

// ExtractPaths creates a list of paths by following edges that are marked as augmented in the flow graph.
// It follows only forward edges that have been augmented (capacity set to 0) and ignores reverse edges.
func ExtractPaths(flowgraph *graph.FlowGraph) [][]*graph.Room {
	var paths [][]*graph.Room
	current := flowgraph.Start
	end := flowgraph.End
	path := []*graph.Room{current.Room}
	visited := map[*graph.FlowNode]bool{
		flowgraph.Start: true,
	}
	// DFS function to explore the flow graph and extract paths
	var dfs func(currentNode, endNode *graph.FlowNode, path []*graph.Room, paths *[][]*graph.Room, visited map[*graph.FlowNode]bool)
	dfs = func(currentNode, endNode *graph.FlowNode, path []*graph.Room, paths *[][]*graph.Room, visited map[*graph.FlowNode]bool) {
		if currentNode == endNode {
			*paths = append(*paths, path)
			return
		}
		for _, edge := range currentNode.Edges {
			if edge.IsAugmented && !edge.IsReverse && !visited[edge.To] { // Follow only edges that have been augmented
				visited[edge.To] = true
				var pathCopy []*graph.Room
				// We append only the room corresponding to the "in" node, not the "out" node, to avoid duplicates in the path
				if edge.To == flowgraph.InNode[edge.To.Room] {
					pathCopy = append(append([]*graph.Room{}, path...), edge.To.Room)
				} else {
					pathCopy = append([]*graph.Room{}, path...)
				}
				dfs(edge.To, end, pathCopy, paths, visited)
				visited[edge.To] = false
			}
		}
	}
	dfs(current, flowgraph.End, path, &paths, visited)
	return paths
}

// AugmentFlow pushes flow through the given edge by setting its capacity to 0 and the reverse edge's capacity to 1, marking it as augmented and the reverse edge as not augmented.
func AugmentFlow(edge *graph.FlowEdge) {
	edge.Capacity = 0
	edge.Reverse.Capacity = 1
	edge.IsAugmented = true
	edge.Reverse.IsAugmented = false
}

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
