package transport

import (
	"encoding/json"
	"log/slog"
	"net/http"

	"github.com/coder/websocket"
)

func WSHandler(w http.ResponseWriter, r *http.Request) {
	conn, err := websocket.Accept(w, r, nil)
	if err != nil {
		slog.Error("websocket accept error", "ERR", err)
		return
	}

	defer conn.CloseNow()

	ctx := r.Context()

	for {
		msgType, data, err := conn.Read(ctx)
		if err != nil {
			slog.Warn("Read err", "ERR", err)
			break
		}

		if msgType != websocket.MessageText {
			slog.Warn("incorect type", "TYPE", msgType)
			continue
		}

		var msg Message
		if err := json.Unmarshal(data, &msg); err != nil {
			slog.Warn("bad message", "MESSAGE", err)
			continue
		}

		switch msg.Type {
		case "input_move":
			var move InputMove
			if err := json.Unmarshal(msg.Payload, &move); err != nil {
				slog.Warn("bad input_move playload", "ERR", err)
				continue
			}

			ndx, ndy := normalize(move.DX, move.DY)

			slog.Info("input_move", "dx", ndx, "dy", ndy, "seq", move.Seq)

		default:
			slog.Warn("unlown type", "TYPE", msg.Type)

		}

	}

}
