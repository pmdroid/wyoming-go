package main

import (
	"fmt"
	"github.com/pmdroid/wyoming-go/pkg/audio"
	"github.com/pmdroid/wyoming-go/pkg/pipeline"
	"github.com/rs/zerolog/log"
	"time"
)

func (h *Handler) OnWakeWordDetected() {
	log.
		Debug().
		Msg("Wake word detected")

	h.wakeWordDetected = true
	h.isResponding = true

	err := h.StopAudio()
	if err != nil {
		log.Error().Err(err).Msg("Failed to stop audio")
	}

	err = h.StopTimer()
	if err != nil {
		log.Error().Err(err).Msg("Failed to stop timer")
	}

	go func() {
		if h.playAwakeSound {
			_, err := audio.OpenWAV(h.otoCtx, "./audio/sounds_awake.wav")
			if err != nil {
				log.Error().Err(err).Msg("Failed to play awake sound")
			}
		}
	}()

	runPipeline := pipeline.RunPipeline{
		StartStage: pipeline.StageASR,
		EndStage:   pipeline.StageTTS,
		SndFormat: audio.Format{
			Rate:     16000,
			Width:    2,
			Channels: 1,
		},
	}

	err = h.WriteEvent(&runPipeline)
	if err != nil {
		log.
			Error().
			Err(err).
			Msg("Failed to write event")

		h.Reset()
		return
	}

	audioStart := audio.Start{
		Format: audio.Format{
			Rate:     h.streamer.SampleRate,
			Width:    h.streamer.BytesPerSample,
			Channels: h.streamer.Channels,
		},
		Timestamp: float64(time.Now().UnixMicro()),
	}

	err = h.WriteEvent(&audioStart)
	if err != nil {
		fmt.Printf("Error writing audio start event: %v\n", err)
		return
	}
}

func (h *Handler) OnStopDetected() {
	log.
		Debug().
		Msg("Stop wake word detected")

	err := h.StopTimer()
	if err != nil {
		log.
			Error().
			Err(err).
			Msg("Failed to stop audio")
	}

	err = h.StopAudio()
	if err != nil {
		log.
			Error().
			Err(err).
			Msg("Failed to stop audio")
	}
}
