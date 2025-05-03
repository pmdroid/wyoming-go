package intent

import (
	"encoding/json"
	"github.com/pmdroid/wyoming-go/pkg/protocol"
)

type Entity struct {
	Name  string      `json:"name"`
	Value interface{} `json:"value,omitempty"`
}

type Recognize struct {
	Text    string                 `json:"text"`
	Context map[string]interface{} `json:"context,omitempty"`
}

func (r *Recognize) FromEvent(event *protocol.Event) error {
	if event.Type != protocol.Recognize {
		return protocol.ErrInvalidEventType(protocol.Recognize)
	}
	return json.Unmarshal(event.GetData(), &r)
}

func (r *Recognize) ToEvent() (*protocol.Event, error) {
	return protocol.NewEvent(protocol.Recognize, r)
}

func (r *Recognize) GetType() protocol.Type {
	return protocol.Recognize
}

type Intent struct {
	Name     string                 `json:"name"`
	Entities []Entity               `json:"entities,omitempty"`
	Text     string                 `json:"text,omitempty"`
	Context  map[string]interface{} `json:"context,omitempty"`
}

func (i *Intent) FromEvent(event *protocol.Event) error {
	if event.Type != protocol.Intent {
		return protocol.ErrInvalidEventType(protocol.Intent)
	}
	return json.Unmarshal(event.GetData(), &i)
}

func (i *Intent) ToEvent() (*protocol.Event, error) {
	return protocol.NewEvent(protocol.Intent, i)
}

type NotRecognized struct {
	Text    string                 `json:"text"`
	Context map[string]interface{} `json:"context,omitempty"`
}

func (nr *NotRecognized) FromEvent(event *protocol.Event) error {
	if event.Type != protocol.NotRecognized {
		return protocol.ErrInvalidEventType(protocol.NotRecognized)
	}
	return json.Unmarshal(event.GetData(), &nr)
}

func (nr *NotRecognized) ToEvent() (*protocol.Event, error) {
	return protocol.NewEvent(protocol.NotRecognized, nr)
}

func (nr *NotRecognized) GetType() protocol.Type {
	return protocol.NotRecognized
}

var _ protocol.BaseEvent = (*Recognize)(nil)
var _ protocol.BaseEvent = (*NotRecognized)(nil)
