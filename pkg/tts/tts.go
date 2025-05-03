package tts

import (
	"encoding/json"
	"github.com/pmdroid/wyoming-go/pkg/protocol"
)

type SynthesizeVoice struct {
	Name     string `json:"name,omitempty"`
	Language string `json:"language,omitempty"`
	Speaker  string `json:"speaker,omitempty"`
}

type Synthesize struct {
	Text  string          `json:"text"`
	Voice SynthesizeVoice `json:"voice,omitempty"`
}

func (s *Synthesize) FromEvent(event *protocol.Event) error {
	if event.Type != protocol.Synthesize {
		return protocol.ErrInvalidEventType(protocol.Synthesize)
	}
	return json.Unmarshal(event.GetData(), &s)
}

func (s *Synthesize) ToEvent() (*protocol.Event, error) {
	return protocol.NewEvent(protocol.Synthesize, s)
}

func (s *Synthesize) GetType() protocol.Type {
	return protocol.Synthesize
}

var _ protocol.BaseEvent = (*Synthesize)(nil)
