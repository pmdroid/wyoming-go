package main

import (
	"fmt"
	"github.com/pmdroid/wyoming-go/pkg/audio"
	"github.com/pmdroid/wyoming-go/pkg/protocol"
	"github.com/rs/zerolog/log"
)

func (h *Handler) HandleRunSatellite() error {
	err := h.streamer.Start()
	if err != nil {
		fmt.Printf("Error starting microphone: %v\n", err)
		return err
	}

	go func() {
		audioEvents := make(chan protocol.BaseEvent)
		h.streamer.StreamAudio(audioEvents)

		for {
			event, ok := <-audioEvents
			if !ok {
				log.Warn().Msg("Stream audio channel is closed")
				break
			}

			if event.GetType() != protocol.AudioChunk {
				continue
			}

			if h.isResponding {
				continue
			}

			audioChunk := event.(*audio.Chunk)
			result, err := h.microWakeWord.ProcessStreaming(audioChunk.GetAudio())
			if err != nil {
				log.Error().Err(err).Msg("Error processing audio")
				break
			}

			if result {
				h.OnWakeWordDetected()
			}
		}
	}()

	if h.enableStopWakeWord {
		go func() {
			audioEvents := make(chan protocol.BaseEvent)
			h.streamer.StreamAudio(audioEvents)

			for {
				event, ok := <-audioEvents
				if !ok {
					log.Warn().Msg("Stream audio channel is closed")
					break
				}

				if (h.audioPlayer == nil || !h.audioPlayer.IsPlaying()) && (h.timerPlayer == nil || !h.timerPlayer.IsPlaying()) {
					continue
				}

				audioChunk := event.(*audio.Chunk)
				result, err := h.stopMicroWakeWord.ProcessStreaming(audioChunk.GetAudio())
				if err != nil {
					log.Error().Err(err).Msg("Error processing audio")
					break
				}

				if result {
					h.OnStopDetected()
				}
			}
		}()
	}

	go func() {
		audioEvents := make(chan protocol.BaseEvent)
		h.streamer.StreamAudio(audioEvents)

		for {
			event, ok := <-audioEvents
			if !ok {
				log.Warn().Msg("Stream audio channel is closed")
				break
			}

			if h.wakeWordDetected {
				err := h.WriteEvent(event)
				if err != nil {
					log.Error().Err(err).Msg("Failed to writing event probably the connection was closed")
				}
			}
		}
	}()

	log.Info().Msg("Satellite is running")
	return nil
}

func (h *Handler) HandlePauseSatellite() error {
	err := h.streamer.Stop()
	if err != nil {
		return err
	}

	return nil
}
