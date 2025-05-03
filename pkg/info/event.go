package info

import (
	"encoding/json"
	"github.com/pmdroid/wyoming-go/pkg/audio"
	"github.com/pmdroid/wyoming-go/pkg/protocol"
)

type Describe struct{}

func (h *Describe) FromEvent(event *protocol.Event) error {
	if event.Type != protocol.Describe {
		return protocol.ErrInvalidEventType(protocol.Describe)
	}

	return json.Unmarshal(event.GetData(), &h)
}

func (h *Describe) ToEvent() (*protocol.Event, error) {
	return protocol.NewEvent(protocol.Describe, h)
}

type Attribution struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}

type Artifact struct {
	Name        string      `json:"name"`
	Attribution Attribution `json:"attribution"`
	Installed   bool        `json:"installed"`
	Description string      `json:"description,omitempty"`
	Version     string      `json:"version,omitempty"`
}

type AsrModel struct {
	Artifact
	Languages []string `json:"languages"`
}

type AsrProgram struct {
	Artifact
	Models []AsrModel `json:"models"`
}

type TTSVoiceSpeaker struct {
	Name string `json:"name"`
}

type TTSVoice struct {
	Artifact
	Languages []string          `json:"languages"`
	Speakers  []TTSVoiceSpeaker `json:"speakers,omitempty"`
}

type TTSProgram struct {
	Artifact
	Voices []TTSVoice `json:"voices"`
}

type HandleModel struct {
	Artifact
	Languages []string `json:"languages"`
}

type HandleProgram struct {
	Artifact
	Models []HandleModel `json:"models"`
}

type WakeModel struct {
	Artifact
	Languages []string `json:"languages"`
	Phrase    string   `json:"phrase,omitempty"`
}

type WakeProgram struct {
	Artifact
	Models []WakeModel `json:"models"`
}

type IntentModel struct {
	Artifact
	Languages []string `json:"languages"`
}

type IntentProgram struct {
	Artifact
	Models []IntentModel `json:"models"`
}

type Satellite struct {
	Artifact
	Area               string   `json:"area"`
	HasVAD             bool     `json:"has_vad,omitempty"`
	ActiveWakeWords    []string `json:"active_wake_words,omitempty"`
	MaxActiveWakeWords int      `json:"max_active_wake_words,omitempty"`
	SupportsTrigger    bool     `json:"supports_trigger,omitempty"`
}

type MicProgram struct {
	Artifact
	MicFormat audio.Format `json:"mic_format"`
}

type SNDProgram struct {
	Artifact
	SndFormat audio.Format `json:"snd_format"`
}

type Info struct {
	Satellite *Satellite      `json:"satellite,omitempty"`
	ASR       []AsrProgram    `json:"asr"`
	TTS       []TTSProgram    `json:"tts"`
	Handle    []HandleProgram `json:"handle"`
	Intent    []IntentProgram `json:"intent"`
	Mic       []MicProgram    `json:"mic"`
	Snd       []SNDProgram    `json:"snd"`
	Wake      []WakeProgram   `json:"wake"`
}

func (i *Info) FromEvent(event *protocol.Event) error {
	if event.Type != protocol.Info {
		return protocol.ErrInvalidEventType(protocol.Info)
	}
	return json.Unmarshal(event.GetData(), i)
}

func (i *Info) ToEvent() (*protocol.Event, error) {
	return protocol.NewEvent(protocol.Info, i)
}

func (i *Info) GetType() protocol.Type {
	return protocol.Info
}

var _ protocol.BaseEvent = (*Info)(nil)
