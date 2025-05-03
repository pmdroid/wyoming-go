package handle

import (
	"encoding/json"
	"github.com/pmdroid/wyoming-go/pkg/protocol"
)

type Handled struct {
	Text    string                 `json:"text,omitempty"`
	Context map[string]interface{} `json:"context,omitempty"`
}

func (h *Handled) FromEvent(event *protocol.Event) error {
	if event.Type != protocol.Handled {
		return protocol.ErrInvalidEventType(protocol.Handled)
	}
	return json.Unmarshal(event.GetData(), &h)
}

func (h *Handled) ToEvent() (*protocol.Event, error) {
	return protocol.NewEvent(protocol.Handled, h)
}

func (h *Handled) GetType() protocol.Type {
	return protocol.Handled
}

type NotHandled struct {
	Text    *string                 `json:"text,omitempty"`
	Context *map[string]interface{} `json:"context,omitempty"`
}

func (h *NotHandled) FromEvent(event *protocol.Event) error {
	if event.Type != protocol.NotHandled {
		return protocol.ErrInvalidEventType(protocol.NotHandled)
	}
	return json.Unmarshal(event.GetData(), &h)
}

func (h *NotHandled) GetType() protocol.Type {
	return protocol.NotHandled
}

func (h *NotHandled) ToEvent() (*protocol.Event, error) {
	return protocol.NewEvent(protocol.NotHandled, h)
}
