package main

import (
	"github.com/pmdroid/wyoming-go/pkg/audio"
	"github.com/pmdroid/wyoming-go/pkg/protocol"
	"github.com/pmdroid/wyoming-go/pkg/snd"
	"time"
)

func (h *Handler) HandleAudioStart(event *protocol.Event) error {
	var audioStart audio.Start
	err := audioStart.FromEvent(event)
	if err != nil {
		return err
	}

	h.chunkReader = audio.NewChunkReader()
	h.audioPlayer = h.otoCtx.NewPlayer(h.chunkReader)
	h.audioPlayer.Play()

	return nil
}

func (h *Handler) HandleAudioChunk(event *protocol.Event) error {
	audioChunk := audio.Chunk{}
	err := audioChunk.FromEvent(event)
	if err != nil {
		return err
	}

	audioData := audioChunk.GetAudio()
	convertedAudio, err := audio.ConvertAudio(audioData, audioChunk, h.sampleRate, h.channels)
	if err != nil {
		return err
	}

	h.chunkReader.AddChunk(convertedAudio)
	return nil
}

func (h *Handler) HandleAudioStop(event *protocol.Event) error {
	h.chunkReader.Close()

	for h.audioPlayer.IsPlaying() {
		time.Sleep(1 * time.Millisecond)
	}

	h.isResponding = false

	playedEvent := &snd.Played{}
	err := h.WriteEvent(playedEvent)
	if err != nil {
		return err
	}

	return h.audioPlayer.Close()
}

func (h *Handler) StopAudio() error {
	if h.chunkReader != nil {
		h.chunkReader.Close()
	}

	if h.audioPlayer != nil && h.audioPlayer.IsPlaying() {
		h.audioPlayer.Pause()
		err := h.audioPlayer.Close()
		if err != nil {
			return err
		}
	}

	return nil
}
