package vad

import (
	"encoding/json"
	"github.com/pmdroid/wyoming-go/pkg/protocol"
)

type VoiceStarted struct {
	Timestamp int64 `json:"timestamp"`
}

func (t *VoiceStarted) FromEvent(event *protocol.Event) error {
	if event.Type != protocol.VoiceStarted {
		return protocol.ErrInvalidEventType(protocol.VoiceStarted)
	}
	return json.Unmarshal(event.GetData(), &t)
}

func (t *VoiceStarted) ToEvent() (*protocol.Event, error) {
	return protocol.NewEvent(protocol.VoiceStarted, t)
}

func (t *VoiceStarted) GetType() protocol.Type {
	return protocol.VoiceStarted
}

type VoiceStopped struct {
	Timestamp int64 `json:"timestamp"`
}

func (t *VoiceStopped) FromEvent(event *protocol.Event) error {
	if event.Type != protocol.VoiceStopped {
		return protocol.ErrInvalidEventType(protocol.VoiceStopped)
	}
	return json.Unmarshal(event.GetData(), &t)
}

func (t *VoiceStopped) ToEvent() (*protocol.Event, error) {
	return protocol.NewEvent(protocol.VoiceStopped, t)
}

func (t *VoiceStopped) GetType() protocol.Type {
	return protocol.VoiceStopped
}

var _ protocol.BaseEvent = (*VoiceStarted)(nil)
var _ protocol.BaseEvent = (*VoiceStopped)(nil)
