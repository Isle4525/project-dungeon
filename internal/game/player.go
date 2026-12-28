package game

const speed = 200

type Input struct {
	DX, DY   float64
	PlayerID string
}

type Player struct {
	X, Y   float64
	DX, DY float64
}

func (p *Player) Step(dt float64) {
	p.X += p.DX * speed * dt
	p.Y += p.DY * speed * dt
}
