package graph

import "testing"

func TestNewRoom(t *testing.T) {
	name := "room1"
	x, y := 1, 2
	room := NewRoom(name, x, y)

	if room.Name != name {
		t.Errorf("expected name %s, got %s, name, room.Name")
	}
	if room.X != x || room.Y != y {
		t.Errorf("expected coordinates (%d, %d), got (%d, %d), x, y, room.X, room.Y")
	}
	if room.Neighbors == nil {
		t.Error("expected Neighbors slice to be initialized, got nil")
	}
}
