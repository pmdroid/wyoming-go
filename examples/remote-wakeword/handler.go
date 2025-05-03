package main

import (
	"fmt"
	"github.com/pmdroid/microwakeword"
	"github.com/pmdroid/wyoming-go/pkg/audio"
	"github.com/pmdroid/wyoming-go/pkg/info"
	"github.com/pmdroid/wyoming-go/pkg/protocol"
	"github.com/pmdroid/wyoming-go/pkg/wake"
	"github.com/rs/zerolog/log"
	"io"
	"net"
	"time"
)

type Handler struct {
	*protocol.EventHandler
	microWakeWord *microwakeword.MicroWakeWord
}

func NewHandler(conn net.Conn) protocol.Handler {
	return &Handler{
		EventHandler: protocol.NewEventHandler(conn),
	}
}

func (h *Handler) Run() error {
	for {
		event, err := h.ReadEvent()
		if err != nil {
			if err != io.EOF {
				log.Error().Err(err).Msg("Error reading event")
			}
			break
		}

		if event == nil {
			continue
		}

		if !h.HandleEvent(event) {
			break
		}
	}

	return h.Disconnect()
}

func (h *Handler) HandleEvent(event *protocol.Event) bool {
	if event.Type == protocol.Describe {
		wakeProgram := info.WakeProgram{
			Artifact: info.Artifact{
				Name:        "microwakework",
				Attribution: info.Attribution{},
				Installed:   true,
				Description: "microwakeword",
				Version:     "1.2.2",
			},
		}

		infoEvent := info.Info{
			Satellite: nil,
			ASR:       make([]info.AsrProgram, 0),
			TTS:       make([]info.TTSProgram, 0),
			Handle:    make([]info.HandleProgram, 0),
			Intent:    make([]info.IntentProgram, 0),
			Mic:       make([]info.MicProgram, 0),
			Snd:       make([]info.SNDProgram, 0),
			Wake:      []info.WakeProgram{wakeProgram},
		}

		err := h.WriteEvent(&infoEvent)
		if err != nil {
			return false
		}

	} else if event.Type == protocol.Detect {
		microWakeWord, err := microwakeword.FromBuiltin(
			"okay_nabu",
			microwakeword.DefaultRefractory,
		)

		if err != nil {
			log.
				Error().
				Err(err).
				Msg("Failed to load builtin model")
		}

		h.microWakeWord = microWakeWord

		fmt.Println("Listening for wake word...")
	} else if event.Type == protocol.AudioChunk {
		audioChunk := audio.Chunk{}
		err := audioChunk.FromEvent(event)
		if err != nil {
			fmt.Println(err)
			return false
		}

		audioBytes := audioChunk.GetAudio()
		result, err := h.microWakeWord.ProcessStreaming(audioBytes)
		if err != nil {
			fmt.Printf("Error processing audio: %v\n", err)
		}

		if result {
			wakeDetection := wake.Detection{
				Name:      "okay_nabu",
				Timestamp: time.Now().UnixNano(),
			}

			err = h.WriteEvent(&wakeDetection)
			if err != nil {
				return false
			}
		}
	}

	return true
}
