package main

import "github.com/pmdroid/wyoming-go/pkg/info"

func (h *Handler) HandleDescribeEvent() error {
	serverInfo := &info.Info{
		Satellite: &info.Satellite{
			Artifact: info.Artifact{
				Name:        "Wyoming Audio Bridge",
				Description: "Connects microphone and wakeword services to Home Assistant",
				Version:     "1.0.0",
				Installed:   true,
				Attribution: info.Attribution{
					Name: "Wyoming Audio Bridge",
					URL:  "https://github.com/pmdroid/wyoming-go",
				},
			},
			ActiveWakeWords:    []string{"default"},
			MaxActiveWakeWords: 1,
			HasVAD:             false,
			SupportsTrigger:    true,
		},
		ASR:    make([]info.AsrProgram, 0),
		TTS:    make([]info.TTSProgram, 0),
		Handle: make([]info.HandleProgram, 0),
		Intent: make([]info.IntentProgram, 0),
		Mic:    make([]info.MicProgram, 0),
		Snd:    make([]info.SNDProgram, 0),
		Wake:   make([]info.WakeProgram, 0),
	}

	return h.WriteEvent(serverInfo)
}
