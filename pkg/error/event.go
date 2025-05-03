package error

import (
	"encoding/json"
	"github.com/pmdroid/wyoming-go/pkg/protocol"
)

type Error struct {
	Text string `json:"text"`
	Code string `json:"code,omitempty"`
}

func (e *Error) FromEvent(event *protocol.Event) error {
	if event.Type != protocol.Error {
		return protocol.ErrInvalidEventType(protocol.Error)
	}
	return json.Unmarshal(event.GetData(), &e)
}

func (e *Error) ToEvent() (*protocol.Event, error) {
	return protocol.NewEvent(protocol.Error, e)
}

func (e *Error) GetType() protocol.Type {
	return protocol.Error
}

var _ protocol.BaseEvent = (*Error)(nil)
