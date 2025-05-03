package microphone

import (
	"github.com/MarkKremer/microphone/v2"
	"github.com/gopxl/beep/v2"
	"github.com/pmdroid/wyoming-go/pkg/audio"
	"github.com/pmdroid/wyoming-go/pkg/protocol"
	"github.com/rs/zerolog/log"
	"time"
)

type Streamer struct {
	SampleRate         int
	BytesPerSample     int
	Channels           int
	chunkSize          int
	started            bool
	stream             *microphone.Streamer
	audioEventChannels []chan protocol.BaseEvent
}

func NewStreamer(sampleRate int, bytesPerSample int, channels int, chunkSize int) *Streamer {
	return &Streamer{
		SampleRate:     sampleRate,
		BytesPerSample: bytesPerSample,
		Channels:       channels,
		chunkSize:      chunkSize * bytesPerSample,
		started:        false,
	}
}

func (s *Streamer) StreamAudio(channel chan protocol.BaseEvent) {
	s.audioEventChannels = append(s.audioEventChannels, channel)
}

func (s *Streamer) InitStreamer() error {
	err := microphone.Init()
	if err != nil {
		log.
			Fatal().
			Err(err).
			Msg("Failed to initialize microphone")

		return err
	}

	s.stream, _, err = microphone.OpenDefaultStream(beep.SampleRate(s.SampleRate), s.Channels)
	if err != nil {
		log.
			Fatal().
			Err(err).
			Msg("Failed to open default microphone stream")

		return err
	}

	err = s.stream.Start()
	if err != nil {
		log.
			Fatal().
			Err(err).
			Msg("Failed to start microphone stream")

		return err
	}

	return nil
}

func (s *Streamer) Start() error {
	audioBuffer := make([][2]float64, s.chunkSize/s.BytesPerSample)
	audioBytes := make([]byte, s.chunkSize)

	go func() {
		for {
			numSamples, success := s.stream.Stream(audioBuffer)
			if !success {
				log.
					Error().
					Msg("Microphone stream stopped")

				break
			}

			for i := 0; i < numSamples && i < s.chunkSize/s.BytesPerSample; i++ {
				sampleFloat := audioBuffer[i][0]
				sampleInt := int16(sampleFloat * 32767.0)

				if i*2+1 < len(audioBytes) {
					audioBytes[i*2] = byte(sampleInt & 0xFF)          // Low byte
					audioBytes[i*2+1] = byte((sampleInt >> 8) & 0xFF) // High byte
				}
			}

			audioChunk := audio.Chunk{
				Format: audio.Format{
					Rate:     s.SampleRate,
					Width:    s.BytesPerSample,
					Channels: s.Channels,
				},
				Timestamp: float64(time.Now().UnixMicro()),
			}
			audioChunk.SetAudio(audioBytes)

			for _, ch := range s.audioEventChannels {
				ch <- &audioChunk
			}
		}
	}()

	return nil
}

func (s *Streamer) Stop() error {
	for _, channel := range s.audioEventChannels {
		close(channel)
	}

	err := s.stream.Stop()
	if err != nil {
		return err
	}
	return nil
}

func (s *Streamer) Close() error {
	err := s.stream.Stop()
	if err != nil {
		return err
	}

	err = microphone.Terminate()
	if err != nil {
		return err
	}
	return nil
}
