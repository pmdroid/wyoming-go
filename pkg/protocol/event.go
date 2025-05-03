package protocol

import (
	"bufio"
	"encoding/json"
	"fmt"
	"github.com/rs/zerolog/log"
	"io"
	"net"
)

type Type string

type BaseEvent interface {
	GetType() Type
	ToEvent() (*Event, error)
	FromEvent(event *Event) error
}

const VERSION = "1.4.5"

type Event struct {
	Type          Type   `json:"type"`
	Version       string `json:"version"`
	DataLength    int    `json:"data_length,omitempty"`
	PayloadLength int    `json:"payload_length,omitempty"`
	data          []byte
	payload       []byte
}

const (
	// Audio
	AudioChunk Type = "audio-chunk"
	AudioStart Type = "audio-start"
	AudioStop  Type = "audio-stop"

	// Satellite
	RunSatellite          Type = "run-satellite"
	PauseSatellite        Type = "pause-satellite"
	StreamingStarted      Type = "streaming-started"
	StreamingStopped      Type = "streaming-stopped"
	SatelliteConnected    Type = "satellite-connected"
	SatelliteDisconnected Type = "satellite-disconnected"

	// Ping/Pong events
	Ping Type = "ping"
	Pong Type = "pong"

	// Info
	Describe Type = "describe"
	Info     Type = "info"

	// Audio
	Played Type = "played"

	//Pipeline
	RunPipeline Type = "run-pipeline"

	//ASR
	Transcribe Type = "transcribe"
	Transcript Type = "transcript"

	// TTS
	Synthesize Type = "synthesize"

	// VAD
	VoiceStarted Type = "voice-started"
	VoiceStopped Type = "voice-stopped"

	// Timer
	TimerStarted   Type = "timer-started"
	TimerUpdated   Type = "timer-updated"
	TimerCancelled Type = "timer-cancelled"
	TimerFinished  Type = "timer-finished"

	//Error
	Error Type = "error"

	//Handle
	Handled    Type = "handled"
	NotHandled Type = "not-handled"

	//Intent
	Intent        Type = "intent"
	Recognize     Type = "recognize"
	NotRecognized Type = "not-recognized"

	//Wake
	Detection   Type = "detection"
	Detect      Type = "detect"
	NotDetected Type = "not-detected"
)

func ErrInvalidEventType(eventType Type) error {
	return fmt.Errorf("invalid event type: %s", eventType)
}

func NewEvent(t Type, data interface{}) (*Event, error) {
	var dataBytes []byte
	var err error

	if data != nil {
		dataBytes, err = json.Marshal(data)
		if err != nil {
			return nil, fmt.Errorf("failed to marshal event data: %w", err)
		}
	}

	return &Event{
		Type:    t,
		data:    dataBytes,
		Version: VERSION,
	}, nil
}

func (e *Event) GetType() Type {
	return e.Type
}

func (e *Event) SetData(data []byte) {
	e.data = data
	e.DataLength = len(data)
}

func (e *Event) GetData() []byte {
	return e.data
}

func (e *Event) SetPayload(payload []byte) {
	e.payload = payload
	e.PayloadLength = len(payload)
}

func (e *Event) GetPayload() []byte {
	return e.payload
}

func ReadEvent(reader *bufio.Reader) (*Event, error) {
	headerLine, err := reader.ReadString('\n')
	if err != nil {
		return nil, fmt.Errorf("failed to read header: %w", err)
	}

	var event Event
	if err := json.Unmarshal([]byte(headerLine), &event); err != nil {
		fmt.Printf("failed to parse header JSON: %w", err)
		return nil, nil
	}

	if event.DataLength > 0 {
		data := make([]byte, event.DataLength)
		if _, err := io.ReadFull(reader, data); err != nil {
			return nil, fmt.Errorf("failed to read event payload: %w", err)
		}

		event.data = data
	}

	if event.PayloadLength > 0 {
		payload := make([]byte, event.PayloadLength)
		if _, err := io.ReadFull(reader, payload); err != nil {
			return nil, fmt.Errorf("failed to read event payload: %w", err)
		}

		event.payload = payload
	}

	if event.Type != AudioChunk && event.Type != Ping {
		log.
			Debug().
			Interface("event", event).
			Int("data_length", event.DataLength).
			Int("payload_length", event.PayloadLength).
			Msg("Received an event")
	}

	return &event, nil
}

func WriteEvent(conn net.Conn, event *Event) error {
	eventToWrite := *event

	if len(event.data) > 0 {
		eventToWrite.DataLength = len(event.data)
	}

	if len(event.payload) > 0 {
		eventToWrite.PayloadLength = len(event.payload)
	}

	eventToWrite.data = nil
	eventToWrite.payload = nil

	headerBytes, err := json.Marshal(eventToWrite)
	if err != nil {
		return fmt.Errorf("failed to marshal event header: %w", err)
	}

	headerWithNewline := append(headerBytes, '\n')
	if _, err := conn.Write(headerWithNewline); err != nil {
		return fmt.Errorf("failed to write event header: %w", err)
	}

	if eventToWrite.DataLength > 0 && len(event.data) > 0 {
		if _, err := conn.Write(event.data); err != nil {
			return fmt.Errorf("failed to write event data: %w", err)
		}
	}

	if event.PayloadLength > 0 && len(event.payload) > 0 {
		if _, err := conn.Write(event.payload); err != nil {
			return fmt.Errorf("failed to write event payload: %w", err)
		}
	}

	if event.Type != AudioChunk && event.Type != Pong {
		log.
			Debug().
			Interface("event", event).
			Int("data_length", eventToWrite.DataLength).
			Int("payload_length", eventToWrite.PayloadLength).
			Msg("Sending event")
	}

	return nil
}
