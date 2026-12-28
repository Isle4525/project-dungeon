package game

import (
	"context"
	"time"
)

const tickRate = 20
const maxPlayer = 4

type Room struct {
	players map[string]*Player
	inputs  chan Input
	done    chan struct{}
	leave   chan string
	join    chan joinReq
}

func NewRoom() *Room {
	return &Room{
		players: make(map[string]*Player),
		inputs:  make(chan Input, 100),
		done:    make(chan struct{}),
		leave:   make(chan string),
		join:    make(chan joinReq),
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
			r.handleInputs(in)

		case <-ticker.C:
			r.tick(dt)

		case req := <-r.join:
			r.handleJoin(req)

		case id := <-r.leave:
			r.handleLeave(id)

		}
	}

}

// Call only from Run; otherwise, a data race will occur.

func (r *Room) handleJoin(req joinReq) {
	if _, erxist := r.players[req.id]; erxist {
		req.reply <- ErrPlayerExists
		return
	}

	if len(r.players) >= maxPlayer {
		req.reply <- ErrRoomFull
		return
	}
	r.players[req.id] = &Player{}
	req.reply <- nil

}

func (r *Room) handleLeave(id string) {
	delete(r.players, id)
}

func (r *Room) handleInputs(in Input) {
	if p, exists := r.players[in.PlayerID]; exists {
		p.DX = in.DX
		p.DY = in.DY
	}

}

func (r *Room) tick(dt float64) {
	for _, p := range r.players {
		p.Step(dt)
	}
}
