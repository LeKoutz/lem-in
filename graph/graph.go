package graph

// represents the current node in the graph
type Room struct {
	Name      string
	Neighbors []*Room
	DistanceFromStart  int
}

// ant farm
type Farm struct {
	Ants  int
	Rooms map[string]*Room
	Start *Room
	End   *Room
}

// -- Flow graph --
// The flow can differ from the original farm topology so we must simulate it separately
type FlowGraph struct {
	Nodes map[*Room]*FlowNode
	Start *FlowNode
	End   *FlowNode
}

// FlowNode represents a node in the flow graph, which corresponds to a room in the farm.
type FlowNode struct {
	Room  *Room
	Edges []*FlowEdge
}

// FlowEdge represents a directed edge in the flow graph, which corresponds to a tunnel between rooms in the farm.
type FlowEdge struct {
	To       *FlowNode
	Capacity int
	Reverse  *FlowEdge
}
