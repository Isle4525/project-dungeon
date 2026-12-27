package game

import (
	"context"
	"errors"
	"testing"
)

func TestRoom_SendAfterClose(t *testing.T) {
	room := NewRoom()
	ctx, cancel := context.WithCancel(context.Background())

	go room.Run(ctx)

	cancel()
	<-room.done

	err := room.Send(context.Background(), Input{PlayerID: "p1", DX: 1})
	if !errors.Is(err, ErrRoomClosed) {
		t.Fatalf("ожидалась ошибка ErrRoomClosed, получено: %v", err)
	}
}
