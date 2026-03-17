package graph

// represents the current node in the graph
type Room struct {
	Name      string
	Neighbors []*Room
	DistanceFromStart  int
	Used bool
}

// ant farm
type Farm struct {
	Ants  int
	Rooms map[string]*Room
	Start *Room
	End   *Room
}
type Ant struct {
    ID   int
    Path []*Room
    Pos  int
}