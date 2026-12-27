package game

import (
	"context"
	"testing"
	"time"
)

func TestRoom_TwoPlayersMove(t *testing.T) {
	p1 := &Player{}
	p2 := &Player{}

	room := &Room{
		players: map[string]*Player{
			"p1": p1,
			"p2": p2,
		},
		inputs: make(chan Input, 10),
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Запускаем игровой цикл в фоне
	done := make(chan struct{})
	go func() {
		room.Run(ctx)
		close(done)
	}()

	// Игрок 1 жмёт вправо (DX = 1), Игрок 2 жмёт вниз (DY = 1)
	room.inputs <- Input{PlayerID: "p1", DX: 1, DY: 0}
	room.inputs <- Input{PlayerID: "p2", DX: 0, DY: 1}
	// Заодно проверим неизвестный ID (не должно быть паники)
	room.inputs <- Input{PlayerID: "unknown", DX: 1, DY: 1}

	// Ждём чуть больше одного тика (при tickRate = 20 один тик = 50 мс)
	time.Sleep(80 * time.Millisecond)

	// Останавливаем комнату и ждём её завершения, чтобы безопасно читать p1 и p2
	cancel()
	<-done

	if p1.X <= 0 || p1.Y != 0 {
		t.Errorf("ожидалось движение p1 вправо (X > 0, Y == 0), получено: X=%v, Y=%v", p1.X, p1.Y)
	}

	if p2.Y <= 0 || p2.X != 0 {
		t.Errorf("ожидалось движение p2 вниз (X == 0, Y > 0), получено: X=%v, Y=%v", p2.X, p2.Y)
	}
}
