package audio

import (
	"encoding/json"
	"github.com/pmdroid/wyoming-go/pkg/protocol"
)

type Format struct {
	Rate     int `json:"rate"`
	Width    int `json:"width"`
	Channels int `json:"channels"`
}

type Start struct {
	Format
	Timestamp float64 `json:"timestamp,omitempty"`
}

func (as *Start) FromEvent(event *protocol.Event) error {
	if event.Type != protocol.AudioStart {
		return protocol.ErrInvalidEventType(protocol.AudioStart)
	}
	return json.Unmarshal(event.GetData(), &as)
}

func (as *Start) ToEvent() (*protocol.Event, error) {
	return protocol.NewEvent(protocol.AudioStart, as)
}

func (as *Start) GetType() protocol.Type {
	return protocol.AudioStart
}

type Stop struct {
	Timestamp float64 `json:"timestamp,omitempty"`
}

func (as *Stop) FromEvent(event *protocol.Event) error {
	if event.Type != protocol.AudioStop {
		return protocol.ErrInvalidEventType(protocol.AudioStop)
	}
	return json.Unmarshal(event.GetData(), &as)
}

func (as *Stop) ToEvent() (*protocol.Event, error) {
	return protocol.NewEvent(protocol.AudioStop, as)
}

func (as *Stop) GetType() protocol.Type {
	return protocol.AudioStop
}

type Chunk struct {
	Format
	Timestamp float64 `json:"timestamp,omitempty"`
	audio     []byte
}

func (ac *Chunk) GetAudio() []byte {
	return ac.audio
}

func (ac *Chunk) SetAudio(audio []byte) {
	ac.audio = audio
}

func (ac *Chunk) FromEvent(event *protocol.Event) error {
	if event.Type != protocol.AudioChunk {
		return protocol.ErrInvalidEventType(protocol.AudioChunk)
	}
	ac.audio = event.GetPayload()
	return json.Unmarshal(event.GetData(), &ac)
}

func (ac *Chunk) ToEvent() (*protocol.Event, error) {
	data := Chunk{
		Format:    ac.Format,
		Timestamp: ac.Timestamp,
	}

	event, err := protocol.NewEvent(protocol.AudioChunk, data)
	if err != nil {
		return nil, err
	}

	event.SetPayload(ac.audio)
	return event, nil
}

func (ac *Chunk) GetType() protocol.Type {
	return protocol.AudioChunk
}

var _ protocol.BaseEvent = (*Chunk)(nil)
var _ protocol.BaseEvent = (*Start)(nil)
var _ protocol.BaseEvent = (*Stop)(nil)
