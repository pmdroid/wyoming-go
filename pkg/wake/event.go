package wake

import (
	"encoding/json"
	"github.com/pmdroid/wyoming-go/pkg/protocol"
)

type Detection struct {
	Name      string `json:"name,omitempty"`
	Timestamp int64  `json:"timestamp,omitempty"`
	Speaker   string `json:"speaker,omitempty"`
}

func (d *Detection) ToEvent() (*protocol.Event, error) {
	return protocol.NewEvent(protocol.Detection, d)
}

func (d *Detection) FromEvent(event *protocol.Event) error {
	if event.Type != protocol.Detection {
		return protocol.ErrInvalidEventType(protocol.Detection)
	}
	return json.Unmarshal(event.GetData(), &d)
}

func (d *Detection) GetType() protocol.Type {
	return protocol.Detection
}

type Detect struct {
	Names []string `json:"names,omitempty"`
}

func (d *Detect) ToEvent() (*protocol.Event, error) {
	return protocol.NewEvent(protocol.Detect, d)
}

func (d *Detect) FromEvent(event *protocol.Event) error {
	if event.Type != protocol.Detect {
		return protocol.ErrInvalidEventType(protocol.Detect)
	}

	return json.Unmarshal(event.GetData(), &d)
}

type NotDetected struct{}

func (nd *NotDetected) ToEvent() (*protocol.Event, error) {
	return protocol.NewEvent(protocol.NotDetected, nd)
}

func (nd *NotDetected) FromEvent(event *protocol.Event) error {
	if event.Type != protocol.NotDetected {
		return protocol.ErrInvalidEventType(protocol.NotDetected)
	}

	return json.Unmarshal(event.GetData(), &nd)
}

func (nd *NotDetected) GetType() protocol.Type {
	return protocol.NotDetected
}

var _ protocol.BaseEvent = (*Detection)(nil)
var _ protocol.BaseEvent = (*NotDetected)(nil)
