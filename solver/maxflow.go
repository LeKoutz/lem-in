package solver

import (
	"lem-in/graph"
	"math"
)

// BuildFlowGraph constructs a flow graph from the given farm.
// It creates flow nodes for each room and adds edges for each tunnel between rooms.
// Each room is split into an "in" node and an "out" node to allow for flow control through the room.
func BuildFlowGraph(farm *graph.Farm) *graph.FlowGraph {
	flowGraph := &graph.FlowGraph{
		InNode:  make(map[*graph.Room]*graph.FlowNode),
		OutNode: make(map[*graph.Room]*graph.FlowNode),
	}
	var capacity int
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
		if room == farm.Start {
			capacity = math.MaxInt
		} else {
			capacity = 1
		}
		AddFlowEdge(flowGraph.InNode[room], flowGraph.OutNode[room], capacity)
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
			if room == farm.Start {
				capacity = math.MaxInt
			} else {
				capacity = 1
			}
			AddFlowEdge(flowGraph.OutNode[room], flowGraph.InNode[neighbor], capacity)
			AddFlowEdge(flowGraph.OutNode[neighbor], flowGraph.InNode[room], 1)
		}
	}
	// Set the start and end nodes in the flow graph
	flowGraph.Start = flowGraph.OutNode[farm.Start]
	flowGraph.End = flowGraph.InNode[farm.End]
	return flowGraph
}

// AddFlowEdge adds a directed edge from 'from' to 'to' with given capacity and a reverse edge with capacity 0.
func AddFlowEdge(from, to *graph.FlowNode, capacity int) {
	forward := &graph.FlowEdge{
		To:       to,
		Capacity: capacity,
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
