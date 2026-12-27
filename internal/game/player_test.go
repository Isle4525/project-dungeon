package game

import (
	"context"
	"testing"
	"time"
)

func TestRunWithInput(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	p := &Player{}
	inputs := make(chan Input)
	done := make(chan struct{})

	// 1. Запускаем игровой цикл в отдельной горутине
	go func() {
		defer close(done) // Гарантированно закроется при выходе из Run
		Run(ctx, p, inputs)
	}()

	// 2. Отправляем команду движения вправо
	inputs <- Input{DX: 1, DY: 0}

	// 3. Ждём пару тиков (1 тик = 50 мс, 120 мс с запасом хватит на 2 тика)
	time.Sleep(120 * time.Millisecond)

	// 4. Отменяем контекст и ждём полного завершения горутины Run
	cancel()
	<-done

	// 5. Горутина Run гарантированно завершилась — теперь читать p.X безопасно
	if p.X <= 0 {
		t.Errorf("expected player to move right (X > 0), got X = %v", p.X)
	}
}
