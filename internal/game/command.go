package game

import "context"

type joinReq struct {
	id    string
	reply chan error
}

func (r *Room) Join(ctx context.Context, id string) error {

	req := joinReq{id: id, reply: make(chan error, 1)}

	select {
	case <-r.done:
		return ErrRoomClosed
	case <-ctx.Done():
		return ctx.Err()
	default:
	}

	select {
	case r.join <- req:
		//
	case <-r.done:
		return ErrRoomClosed

	case <-ctx.Done():
		return ctx.Err()

	}

	select {
	case err := <-req.reply:
		return err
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
		return ctx.Err()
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
