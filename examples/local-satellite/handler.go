package main

import (
	"github.com/ebitengine/oto/v3"
	"github.com/pmdroid/microwakeword"
	"github.com/pmdroid/wyoming-go/pkg/audio"
	"github.com/pmdroid/wyoming-go/pkg/microphone"
	"github.com/pmdroid/wyoming-go/pkg/ping"
	"github.com/pmdroid/wyoming-go/pkg/protocol"
	"github.com/pmdroid/wyoming-go/pkg/timer"
	"github.com/rs/zerolog/log"
	"io"
	"net"
)

type Handler struct {
	*protocol.EventHandler
	otoCtx      *oto.Context
	chunkReader *audio.ChunkReader
	audioPlayer *oto.Player
	timerPlayer *oto.Player

	wakeWordDetected bool
	isResponding     bool
	keepTimerPlaying bool

	timers            map[string]*timer.Timer
	streamer          *microphone.Streamer
	microWakeWord     *microwakeword.MicroWakeWord
	stopMicroWakeWord *microwakeword.MicroWakeWord

	sampleRate int
	channels   int

	playAwakeSound     bool
	playDoneSound      bool
	enableStopWakeWord bool
}

func NewHandler(
	conn net.Conn,
	otoCtx *oto.Context,
	sampleRate int,
	channels int,
	streamer *microphone.Streamer,
	microWakeWord *microwakeword.MicroWakeWord,
	stopMicroWakeWord *microwakeword.MicroWakeWord,
	playAwakeSound, playDoneSound, enableStopWakeWord bool,
) (error, *Handler) {
	handler := &Handler{
		EventHandler:       protocol.NewEventHandler(conn),
		otoCtx:             otoCtx,
		sampleRate:         sampleRate,
		channels:           channels,
		streamer:           streamer,
		microWakeWord:      microWakeWord,
		stopMicroWakeWord:  stopMicroWakeWord,
		timers:             make(map[string]*timer.Timer),
		playAwakeSound:     playAwakeSound,
		playDoneSound:      playDoneSound,
		enableStopWakeWord: enableStopWakeWord,
	}

	return nil, handler
}

func (h *Handler) SendPongEvent() error {
	pongEvent := ping.Pong{}
	return h.WriteEvent(&pongEvent)
}

func (h *Handler) HandleEvent(event *protocol.Event) error {
	switch event.Type {
	case protocol.Describe:
		return h.HandleDescribeEvent()
	case protocol.Ping:
		return h.SendPongEvent()
	case protocol.RunSatellite:
		return h.HandleRunSatellite()
	case protocol.AudioStart:
		return h.HandleAudioStart(event)
	case protocol.AudioChunk:
		return h.HandleAudioChunk(event)
	case protocol.AudioStop:
		return h.HandleAudioStop(event)
	case protocol.VoiceStarted:
		// not needed because we know that voice has been detected by the wakeword
	case protocol.VoiceStopped:
		return h.HandleVoiceStopped()
	case protocol.TimerStarted:
		return h.HandleTimerStarted(event)
	case protocol.TimerUpdated:
		return h.HandleTimerUpdated(event)
	case protocol.TimerCancelled:
		return h.HandleTimerCancelled(event)
	case protocol.TimerFinished:
		return h.HandleTimerFinished(event)
	case protocol.Error:
		h.Reset()
		break
	}

	return nil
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

		err = h.HandleEvent(event)
		if err != nil {
			log.Error().Err(err).Msg("Failed to handle event")
		}
	}

	return h.Disconnect()
}

func (h *Handler) Reset() {
	log.Info().Msg("Resetting handler")

	h.wakeWordDetected = false
	h.isResponding = false

	err := h.StopAudio()
	if err != nil {
		log.Error().Err(err).Msg("Failed to stop audio")
	}

	err = h.StopTimer()
	if err != nil {
		log.Error().Err(err).Msg("Failed to stop timer")
	}
}
