package graph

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
// create a new room with the given name and coordinates
func NewRoom(name string, x, y int) *Room {
	return &Room{
		Name: name,
		X: x,
		Y: y,
		Neighbors: make([]*Room, 0), // initialize neighbors slice
	}
}
