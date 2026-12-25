package transport

import (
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
			break
		}

		err = conn.Write(ctx, msgType, data)
		if err != nil {
			break
		}
	}
}
