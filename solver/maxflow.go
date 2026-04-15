package solver

import (
	"lem-in/graph"
)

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
					visited[edge.To] = false
				} else {
					pathCopy = append([]*graph.Room{}, path...)
				}
				dfs(edge.To, end, pathCopy, paths, visited)
			}
		}
	}
	dfs(current, flowgraph.End, path, &paths, visited)
	return paths
}
