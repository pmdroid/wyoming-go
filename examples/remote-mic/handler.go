package main

import (
	"github.com/pmdroid/wyoming-go/pkg/audio"
	"github.com/pmdroid/wyoming-go/pkg/microphone"
	"github.com/pmdroid/wyoming-go/pkg/protocol"
	"github.com/rs/zerolog/log"
	"net"
	"time"
)

type Handler struct {
	*protocol.EventHandler
	channels       int
	sampleRate     int
	bytesPerSample int
	chunkSize      int
	streamer       *microphone.Streamer
}

func NewHandler(conn net.Conn, streamer *microphone.Streamer) protocol.Handler {
	return &Handler{
		EventHandler: protocol.NewEventHandler(conn),
		streamer:     streamer,
	}
}

func (h *Handler) Run() error {
	log.
		Debug().
		Int("sampleRate", h.sampleRate).
		Int("channels", h.channels).
		Int("bytesPerSample", h.bytesPerSample).
		Msg("Starting microphone handler")

	audioStart := audio.Start{
		Format: audio.Format{
			Rate:     h.sampleRate,
			Width:    h.bytesPerSample,
			Channels: h.channels,
		},
		Timestamp: float64(time.Now().UnixMicro()),
	}

	err := h.WriteEvent(&audioStart)
	if err != nil {
		log.
			Error().
			Err(err).
			Msg("Failed to writing event")
		return err
	}

	audioEvents := make(chan protocol.BaseEvent)
	h.streamer.StreamAudio(audioEvents)

	for {
		event, ok := <-audioEvents
		if !ok {
			log.Warn().Msg("Stream audio channel is closed")
			break
		}

		err := h.WriteEvent(event)
		if err != nil {
			log.Error().Err(err).Msg("Failed to writing event probably the connection was closed")
		}
	}
	
	return nil
}
