package game

import (
	"context"
	"errors"
	"testing"
	"time"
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

func TestRoomJoinLimitAndLeave(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	room := NewRoom()
	go room.Run(ctx)

	// 1. Первые 4 игрока успешно входят
	for _, id := range []string{"p1", "p2", "p3", "p4"} {
		if err := room.Join(ctx, id); err != nil {
			t.Fatalf("expected player %s to join, got error: %v", id, err)
		}
	}

	// 2. Пятый игрок получает ErrRoomFull
	err := room.Join(ctx, "p5")
	if !errors.Is(err, ErrRoomFull) {
		t.Fatalf("expected ErrRoomFull for 5th player, got: %v", err)
	}

	// 3. Первый игрок выходит — место освобождается
	if err := room.Leave(ctx, "p1"); err != nil {
		t.Fatalf("expected p1 to leave without error, got: %v", err)
	}

	// 4. Теперь пятый игрок успешно входит
	if err := room.Join(ctx, "p5"); err != nil {
		t.Fatalf("expected p5 to join after p1 left, got error: %v", err)
	}
}
