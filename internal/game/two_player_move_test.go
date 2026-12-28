package game

import (
	"context"
	"testing"
	"time"
)

func TestRoom_TwoPlayersMove(t *testing.T) {
	room := NewRoom()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Запускаем игровой цикл в фоне
	go room.Run(ctx)

	// Добавляем игроков через публичный API
	if err := room.Join(ctx, "p1"); err != nil {
		t.Fatalf("не удалось добавить p1: %v", err)
	}
	if err := room.Join(ctx, "p2"); err != nil {
		t.Fatalf("не удалось добавить p2: %v", err)
	}

	// Игрок 1 жмёт вправо (DX = 1), Игрок 2 жмёт вниз (DY = 1)
	if err := room.Send(ctx, Input{PlayerID: "p1", DX: 1, DY: 0}); err != nil {
		t.Fatalf("ошибка отправки инпута p1: %v", err)
	}
	if err := room.Send(ctx, Input{PlayerID: "p2", DX: 0, DY: 1}); err != nil {
		t.Fatalf("ошибка отправки инпута p2: %v", err)
	}
	// Заодно проверим неизвестный ID (не должно быть паники)
	if err := room.Send(ctx, Input{PlayerID: "unknown", DX: 1, DY: 1}); err != nil {
		t.Fatalf("ошибка отправки инпута unknown: %v", err)
	}

	// Ждём чуть больше одного тика (при tickRate = 20 один тик = 50 мс)
	time.Sleep(80 * time.Millisecond)

	// Останавливаем комнату и ждём закрытия room.done, чтобы безопасно читать room.players
	cancel()
	<-room.done

	p1 := room.players["p1"]
	p2 := room.players["p2"]

	if p1.X <= 0 || p1.Y != 0 {
		t.Errorf("ожидалось движение p1 вправо (X > 0, Y == 0), получено: X=%v, Y=%v", p1.X, p1.Y)
	}

	if p2.Y <= 0 || p2.X != 0 {
		t.Errorf("ожидалось движение p2 вниз (X == 0, Y > 0), получено: X=%v, Y=%v", p2.X, p2.Y)
	}
}
