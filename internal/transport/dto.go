package transport

import "encoding/json"

type Message struct {
	Type    string          `json:"type"`
	Payload json.RawMessage `json:"payload"`
}

type InputMove struct {
	DX  float64 `json:"dx"`
	DY  float64 `json:"dy"`
	Seq uint32  `json:"seq"`
}
