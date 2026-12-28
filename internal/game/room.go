package game

import (
	"context"
	"errors"
	"time"
)

var ErrRoomClosed = errors.New("room is closed")

type Input struct {
	DX, DY   float64
	PlayerID string
}

type Player struct {
	X, Y   float64
	DX, DY float64
}

type Room struct {
	players map[string]*Player
	inputs  chan Input
	done    chan struct{}
	leave   chan string
	join    chan string
}

const speed = 200
const tickRate = 20

func NewRoom() *Room {
	return &Room{
		players: make(map[string]*Player),
		inputs:  make(chan Input, 100),
		done:    make(chan struct{}),
		leave:   make(chan string),
		join:    make(chan string),
	}
}

func (p *Player) Step(dt float64) {
	p.X += p.DX * speed * dt
	p.Y += p.DY * speed * dt
}

func (r *Room) Join(ctx context.Context, id string) error {
	select {
	case <-r.done:
		return ErrRoomClosed
	case <-ctx.Done():
		return ctx.Err()
	default:
	}

	select {
	case r.join <- id:
		return nil
	case <-r.done:
		return ErrRoomClosed
	case <-ctx.Done():
		return ctx.Err()

	}
}

func (r *Room) Leave(ctx context.Context, id string) error {
	select {
	case <-r.done:
		return ErrRoomClosed
	case <-ctx.Done():
		ctx.Err()
	default:
	}

	select {
	case r.leave <- id:
		return nil
	case <-r.done:
		return ErrRoomClosed
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (r *Room) Send(ctx context.Context, in Input) error {
	select {
	case <-r.done:
		return ErrRoomClosed
	case <-ctx.Done():
		return ctx.Err()
	default:
	}

	select {
	case r.inputs <- in:
		return nil
	case <-r.done:
		return ErrRoomClosed
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (r *Room) Run(ctx context.Context) {
	interval := time.Second / tickRate
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	defer close(r.done)

	dt := interval.Seconds()

	for {
		select {
		case <-ctx.Done():
			return

		case in, ok := <-r.inputs:
			if !ok {
				return
			}

			if p, exists := r.players[in.PlayerID]; exists {
				p.DX = in.DX
				p.DY = in.DY
			}

		case <-ticker.C:
			for _, p := range r.players {
				p.Step(dt)
			}
		}
	}

}
