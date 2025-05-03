package timer

import (
	"encoding/json"
	"github.com/pmdroid/wyoming-go/pkg/protocol"
)

type Timer struct {
	ID           string `json:"id"`
	TotalSeconds int    `json:"total_seconds"`
}

type Started struct {
	Timer
	Name         *string `json:"name,omitempty"`
	TotalSeconds int     `json:"total_seconds"`
	StartHours   *int    `json:"start_hours,omitempty"`
	StartMinutes *int    `json:"start_minutes,omitempty"`
	StartSeconds *int    `json:"start_seconds,omitempty"`
}

func (ts *Started) ToEvent() (*protocol.Event, error) {
	return protocol.NewEvent(protocol.TimerStarted, ts)
}

func (ts *Started) FromEvent(event *protocol.Event) error {
	if event.Type != protocol.TimerStarted {
		return protocol.ErrInvalidEventType(protocol.TimerStarted)
	}
	return json.Unmarshal(event.GetData(), &ts)
}

func (ts *Started) GetType() protocol.Type {
	return protocol.TimerStarted
}

type Updated struct {
	Timer
	IsActive bool `json:"is_active"`
}

func (tu *Updated) ToEvent() (*protocol.Event, error) {
	return protocol.NewEvent(protocol.TimerUpdated, tu)
}

func (tu *Updated) FromEvent(event *protocol.Event) error {
	if event.Type != protocol.TimerUpdated {
		return protocol.ErrInvalidEventType(protocol.TimerUpdated)
	}
	return json.Unmarshal(event.GetData(), &tu)
}

func (tu *Updated) GetType() protocol.Type {
	return protocol.TimerUpdated
}

type Cancelled struct {
	Timer
}

func (tc *Cancelled) ToEvent() (*protocol.Event, error) {
	return protocol.NewEvent(protocol.TimerCancelled, tc)
}

func (tc *Cancelled) FromEvent(event *protocol.Event) error {
	if event.Type != protocol.TimerCancelled {
		return protocol.ErrInvalidEventType(protocol.TimerCancelled)
	}
	return json.Unmarshal(event.GetData(), &tc)
}

func (tc *Cancelled) GetType() protocol.Type {
	return protocol.TimerCancelled
}

type Finished struct {
	Timer
}

func (tf *Finished) ToEvent() (*protocol.Event, error) {
	return protocol.NewEvent(protocol.TimerFinished, tf)
}

func (tf *Finished) FromEvent(event *protocol.Event) error {
	if event.Type != protocol.TimerFinished {
		return protocol.ErrInvalidEventType(protocol.TimerFinished)
	}
	return json.Unmarshal(event.GetData(), &tf)
}

func (tf *Finished) GetType() protocol.Type {
	return protocol.TimerFinished
}

var _ protocol.BaseEvent = (*Started)(nil)
var _ protocol.BaseEvent = (*Cancelled)(nil)
var _ protocol.BaseEvent = (*Finished)(nil)
var _ protocol.BaseEvent = (*Updated)(nil)
