package game

import "testing"

func TestPlayerStep(t *testing.T) {
	p := &Player{
		X:  0,
		Y:  0,
		DX: 1,
		DY: 0,
	}

	p.Step(0.5)

	wantX := 100.0
	if p.X != wantX {
		t.Errorf("got X = %v, want %v", p.X, wantX)
	}
}
