package main

import (
	"github.com/pmdroid/wyoming-go/pkg/audio"
	"github.com/rs/zerolog/log"
)

func (h *Handler) HandleVoiceStopped() error {
	log.Debug().Msg("Voice stopped")
	h.wakeWordDetected = false

	if h.playDoneSound {
		_, err := audio.OpenWAV(h.otoCtx, "./audio/sounds_done.wav")
		if err != nil {
			log.Error().Err(err).Msg("Failed to play done sound")
		}
	}

	return nil
}
