package asr

import (
	"encoding/json"
	"github.com/pmdroid/wyoming-go/pkg/protocol"
)

type Transcribe struct {
	Name     string                 `json:"name,omitempty"`
	Language string                 `json:"language,omitempty"`
	Context  map[string]interface{} `json:"context,omitempty"`
}

func (t *Transcribe) FromEvent(event *protocol.Event) error {
	if event.Type != protocol.Transcribe {
		return protocol.ErrInvalidEventType(protocol.Transcribe)
	}
	return json.Unmarshal(event.GetData(), &t)
}

func (t *Transcribe) ToEvent() (*protocol.Event, error) {
	return protocol.NewEvent(protocol.Transcribe, t)
}

func (t *Transcribe) GetType() protocol.Type {
	return protocol.Transcribe
}

type Transcript struct {
	Text     string                 `json:"text,omitempty"`
	Language string                 `json:"language,omitempty"`
	Context  map[string]interface{} `json:"context,omitempty"`
}

func (t *Transcript) FromEvent(event *protocol.Event) error {
	if event.Type != protocol.Transcript {
		return protocol.ErrInvalidEventType(protocol.Transcript)
	}
	return json.Unmarshal(event.GetData(), &t)
}

func (t *Transcript) ToEvent() (*protocol.Event, error) {
	return protocol.NewEvent(protocol.Transcript, t)
}

func (t *Transcript) GetType() protocol.Type {
	return protocol.Transcript
}

var _ protocol.BaseEvent = (*Transcribe)(nil)
var _ protocol.BaseEvent = (*Transcript)(nil)
