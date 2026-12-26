package game

import (
	"context"
	"time"
)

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

func Run(ctx context.Context, p *Player) {
	interval := time.Second / tickRate
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	dt := interval.Seconds()

	for {
		select {
		case <-ctx.Done():
			return

		case <-ticker.C:
			p.Step(dt)
		}
	}

}
