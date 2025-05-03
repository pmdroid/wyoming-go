package ping

import (
	"encoding/json"
	"github.com/pmdroid/wyoming-go/pkg/protocol"
)

type Ping struct {
	Text string `json:"text,omitempty"`
}

type Pong struct {
	Text string `json:"text,omitempty"`
}

func (p *Ping) FromEvent(event *protocol.Event) error {
	if event.Type != protocol.Ping {
		return protocol.ErrInvalidEventType(protocol.Ping)
	}
	return json.Unmarshal(event.GetData(), &p)
}

func (p *Ping) ToEvent() (*protocol.Event, error) {
	return protocol.NewEvent(protocol.Pong, p)
}

func (p *Ping) GetType() protocol.Type {
	return protocol.Ping
}

func (p *Pong) FromEvent(event *protocol.Event) error {
	if event.Type != protocol.Ping {
		return protocol.ErrInvalidEventType(protocol.Ping)
	}
	return json.Unmarshal(event.GetData(), &p)
}

func (p *Pong) ToEvent() (*protocol.Event, error) {
	return protocol.NewEvent(protocol.Pong, p)
}

func (p *Pong) GetType() protocol.Type {
	return protocol.Pong
}

var _ protocol.BaseEvent = (*Ping)(nil)
var _ protocol.BaseEvent = (*Pong)(nil)
