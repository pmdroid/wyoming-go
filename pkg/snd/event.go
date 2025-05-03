package snd

import (
	"encoding/json"
	"github.com/pmdroid/wyoming-go/pkg/protocol"
)

type Played struct{}

func (ap *Played) FromEvent(event *protocol.Event) error {
	if event.Type != protocol.Played {
		return protocol.ErrInvalidEventType(protocol.Played)
	}
	return json.Unmarshal(event.GetData(), &ap)
}

func (ap *Played) ToEvent() (*protocol.Event, error) {
	return protocol.NewEvent(protocol.Played, ap)
}

func (ap *Played) GetType() protocol.Type {
	return protocol.Played
}

var _ protocol.BaseEvent = (*Played)(nil)
