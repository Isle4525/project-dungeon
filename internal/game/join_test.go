package game

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestRoomJoinFull(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	room := NewRoom()
	go room.Run(ctx)

	for _, id := range []string{"p1", "p2", "p3", "p4"} {
		if err := room.Join(ctx, id); err != nil {
			t.Fatalf("player %s failed to join: %v", id, err)
		}
	}

	if err := room.Join(ctx, "p5"); !errors.Is(err, ErrRoomFull) {
		t.Fatalf("expected ErrRoomFull, got %v", err)
	}
}
