package main

import (
	"github.com/pmdroid/wyoming-go/pkg/audio"
	"github.com/pmdroid/wyoming-go/pkg/protocol"
	"github.com/pmdroid/wyoming-go/pkg/timer"
	"io"
	"time"
)

func (h *Handler) HandleTimerStarted(event *protocol.Event) error {
	var timerStarted timer.Started
	err := timerStarted.FromEvent(event)
	if err != nil {
		return err
	}

	h.timers[timerStarted.ID] = &timer.Timer{
		ID:           timerStarted.ID,
		TotalSeconds: timerStarted.TotalSeconds,
	}

	return nil
}

func (h *Handler) HandleTimerUpdated(event *protocol.Event) error {
	var timerUpdated timer.Updated
	err := timerUpdated.FromEvent(event)
	if err != nil {
		return err
	}

	h.timers[timerUpdated.ID].TotalSeconds = timerUpdated.TotalSeconds
	if !timerUpdated.IsActive {
		delete(h.timers, timerUpdated.ID)
	}

	return nil
}

func (h *Handler) HandleTimerFinished(event *protocol.Event) error {
	var timerFinished timer.Finished
	err := timerFinished.FromEvent(event)
	if err != nil {
		return err
	}

	h.timerPlayer, err = audio.OpenWAV(h.otoCtx, "./audio/timer_finished.wav")
	if err != nil {
		return err
	}

	h.keepTimerPlaying = true
	for h.keepTimerPlaying {
		for h.timerPlayer.IsPlaying() {
			time.Sleep(time.Millisecond)
		}

		_, err := h.timerPlayer.Seek(0, io.SeekStart)
		if err != nil {
			return err
		}

		h.timerPlayer.Play()
	}

	err = h.timerPlayer.Close()
	if err != nil {
		return err
	}

	delete(h.timers, timerFinished.ID)
	return nil
}

func (h *Handler) HandleTimerCancelled(event *protocol.Event) error {
	var timerCancelled timer.Cancelled
	err := timerCancelled.FromEvent(event)
	if err != nil {
		return err
	}

	delete(h.timers, timerCancelled.ID)
	return nil
}

func (h *Handler) StopTimer() error {
	h.keepTimerPlaying = false
	
	if h.timerPlayer != nil && h.timerPlayer.IsPlaying() {
		h.timerPlayer.Pause()
		err := h.timerPlayer.Close()
		if err != nil {
			return err
		}
	}

	return nil
}
