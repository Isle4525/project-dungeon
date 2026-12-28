package game

import "errors"

var (
	ErrRoomClosed   = errors.New("room is closed")
	ErrRoomFull     = errors.New("room is full")
	ErrPlayerExists = errors.New("player already exists")
)
