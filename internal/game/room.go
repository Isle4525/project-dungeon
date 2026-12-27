package game

import (
	"context"
	"time"
)

type Input struct {
	DX, DY float64
}

type Player struct {
	X, Y   float64
	DX, DY float64
}

const speed = 200
const tickRate = 20

func (p *Player) Step(dt float64) {
	p.X += p.DX * speed * dt
	p.Y += p.DY * speed * dt
}

func Run(ctx context.Context, p *Player, inputs <-chan Input) {
	interval := time.Second / tickRate
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	dt := interval.Seconds()

	for {
		select {
		case <-ctx.Done():
			return

		case in, ok := <-inputs:
			if !ok {
				return
			}
			p.DX = in.DX
			p.DY = in.DY

		case <-ticker.C:
			p.Step(dt)
		}
	}

}
