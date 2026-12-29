package game

/*
	TODO:
	1) Структура PlayerState (ID, X, Y) и Snapshot (Players []PlayerState).
	2) У joinReq и Player появляется канал out chan Snapshot с буфером 1. Join возвращает его вместе с ошибкой: (<-chan Snapshot, error).
	3) На тике после Step собери снимок и отправь каждому игроку.
	4) Отправка обязательно через select с default: если игрок не успевает читать, пропускаем кадр, а не тормозим всю комнату.
	5) При leave и остановке комнаты закрой out.
*/

type PlayerState struct {
	ID   string
	X, Y float64
}

type Snapshot struct {
	Players []PlayerState
}
