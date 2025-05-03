package pipeline

import (
	"encoding/json"
	"fmt"
	"github.com/pmdroid/wyoming-go/pkg/audio"
	"github.com/pmdroid/wyoming-go/pkg/protocol"
)

type Stage string

const (
	StageWake   Stage = "wake"
	StageASR    Stage = "asr"
	StageIntent Stage = "intent"
	StageHandle Stage = "handle"
	StageTTS    Stage = "tts"
)

type RunPipeline struct {
	StartStage    Stage        `json:"start_stage"`
	EndStage      Stage        `json:"end_stage"`
	WakeWordName  string       `json:"wake_word_name,omitempty"`
	WakeWordNames []string     `json:"wake_word_names,omitempty"`
	AnnounceText  string       `json:"announce_text,omitempty"`
	RestartOnEnd  bool         `json:"restart_on_end"`
	SndFormat     audio.Format `json:"snd_format,omitempty"`
}

func (r *RunPipeline) Validate() error {
	startValid := true
	endValid := true

	switch r.StartStage {
	case StageWake:
		if r.EndStage != StageWake &&
			r.EndStage != StageASR &&
			r.EndStage != StageIntent &&
			r.EndStage != StageHandle &&
			r.EndStage != StageTTS {
			endValid = false
		}
	case StageASR:
		if r.EndStage != StageASR &&
			r.EndStage != StageIntent &&
			r.EndStage != StageHandle &&
			r.EndStage != StageTTS {
			endValid = false
		}
	case StageIntent:
		if r.EndStage != StageIntent &&
			r.EndStage != StageHandle &&
			r.EndStage != StageTTS {
			endValid = false
		}
	case StageHandle:
		if r.EndStage != StageHandle &&
			r.EndStage != StageTTS {
			endValid = false
		}
	case StageTTS:
		if r.EndStage != StageTTS {
			endValid = false
		}
	default:
		startValid = false
	}

	if !startValid {
		return fmt.Errorf("invalid start stage: %s", r.StartStage)
	}

	if !endValid {
		return fmt.Errorf("invalid end stage: %s", r.EndStage)
	}

	return nil
}

func (r *RunPipeline) ToEvent() (*protocol.Event, error) {
	if err := r.Validate(); err != nil {
		return nil, err
	}
	return protocol.NewEvent(protocol.RunPipeline, r)
}

func (r *RunPipeline) FromEvent(event *protocol.Event) error {
	if event.Type != protocol.RunPipeline {
		return protocol.ErrInvalidEventType(protocol.RunPipeline)
	}
	return json.Unmarshal(event.GetData(), &r)
}

func (r *RunPipeline) GetType() protocol.Type {
	return protocol.RunPipeline
}

var _ protocol.BaseEvent = (*RunPipeline)(nil)
