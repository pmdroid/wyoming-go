package satellite

import (
	"encoding/json"
	"github.com/pmdroid/wyoming-go/pkg/protocol"
)

type Run struct{}

func (rs *Run) ToEvent() (*protocol.Event, error) {
	return protocol.NewEvent(protocol.RunSatellite, rs)
}

func (rs *Run) FromEvent(event *protocol.Event) error {
	if event.Type != protocol.RunSatellite {
		return protocol.ErrInvalidEventType(protocol.RunSatellite)
	}

	return json.Unmarshal(event.GetData(), &rs)
}

func (rs *Run) GetType() protocol.Type {
	return protocol.RunSatellite
}

type Pause struct{}

func (ps *Pause) ToEvent() (*protocol.Event, error) {
	return protocol.NewEvent(protocol.PauseSatellite, ps)
}

func (ps *Pause) FromEvent(event *protocol.Event) error {
	if event.Type != protocol.PauseSatellite {
		return protocol.ErrInvalidEventType(protocol.PauseSatellite)
	}

	return json.Unmarshal(event.GetData(), &ps)
}

func (ps *Pause) GetType() protocol.Type {
	return protocol.PauseSatellite
}

type StreamingStarted struct{}

func (st *StreamingStarted) ToEvent() (*protocol.Event, error) {
	return protocol.NewEvent(protocol.StreamingStarted, st)
}

func (st *StreamingStarted) FromEvent(event *protocol.Event) error {
	if event.Type != protocol.StreamingStarted {
		return protocol.ErrInvalidEventType(protocol.StreamingStarted)
	}
	return json.Unmarshal(event.GetData(), &st)
}

func (st *StreamingStarted) GetType() protocol.Type {
	return protocol.StreamingStarted
}

type StreamingStopped struct{}

func (st *StreamingStopped) ToEvent() (*protocol.Event, error) {
	return protocol.NewEvent(protocol.StreamingStopped, st)
}

func (st *StreamingStopped) FromEvent(event *protocol.Event) error {
	if event.Type != protocol.StreamingStopped {
		return protocol.ErrInvalidEventType(protocol.StreamingStopped)
	}
	return json.Unmarshal(event.GetData(), &st)
}

func (st *StreamingStopped) GetType() protocol.Type {
	return protocol.StreamingStopped
}

type Connected struct{}

func (sc *Connected) ToEvent() (*protocol.Event, error) {
	return protocol.NewEvent(protocol.SatelliteConnected, sc)
}

func (sc *Connected) FromEvent(event *protocol.Event) error {
	if event.Type != protocol.SatelliteConnected {
		return protocol.ErrInvalidEventType(protocol.SatelliteConnected)
	}

	return json.Unmarshal(event.GetData(), &sc)
}

func (sc *Connected) GetType() protocol.Type {
	return protocol.SatelliteConnected
}

type Disconnected struct{}

func (sd *Disconnected) ToEvent() (*protocol.Event, error) {
	return protocol.NewEvent(protocol.SatelliteDisconnected, sd)
}

func (sd *Disconnected) FromEvent(event *protocol.Event) error {
	if event.Type != protocol.SatelliteDisconnected {
		return protocol.ErrInvalidEventType(protocol.SatelliteDisconnected)
	}
	return json.Unmarshal(event.GetData(), &sd)
}

func (sd *Disconnected) GetType() protocol.Type {
	return protocol.SatelliteDisconnected
}

var _ protocol.BaseEvent = (*Run)(nil)
var _ protocol.BaseEvent = (*Pause)(nil)
var _ protocol.BaseEvent = (*Connected)(nil)
var _ protocol.BaseEvent = (*Disconnected)(nil)
var _ protocol.BaseEvent = (*StreamingStarted)(nil)
var _ protocol.BaseEvent = (*StreamingStopped)(nil)
