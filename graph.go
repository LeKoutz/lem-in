package main

// represents the current node in the graph
type Room struct {
	Name string
	X, Y int
	Neighbors []*Room
	IsStart bool
	IsEnd bool
	Visited bool // needed for pathfinding
	Parent *Room // helper for paths
}
// ant farm
type Farm struct {
	Ants int
	Rooms map[string]*Room
	Start *Room
	End *Room
}
