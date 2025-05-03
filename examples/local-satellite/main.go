package main

import (
	"context"
	"flag"
	"fmt"
	"github.com/ebitengine/oto/v3"
	"github.com/pmdroid/microwakeword"
	"github.com/pmdroid/wyoming-go/pkg/microphone"
	"github.com/pmdroid/wyoming-go/pkg/protocol"
	"github.com/pmdroid/wyoming-go/pkg/server"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
	"net"
	"os"
)

func main() {
	debug := flag.Bool("debug", false, "Debug server")
	serverPort := flag.Int("port", 12423, "Port to listen on")
	noAdvertise := flag.Bool("no-advertise", false, "Disable mDNS/Zeroconf advertising")
	playAwakeSound := flag.Bool("play-awake-sound", false, "Should play sound when wakeword is detected")
	playDoneSound := flag.Bool("play-done-sound", false, "Should play sound when voice command is finished")
	enableStopWakeWord := flag.Bool("enable-stop-wakeword", false, "Should to stop without saying the wakeword")
	flag.Parse()

	zerolog.SetGlobalLevel(zerolog.DebugLevel)
	if *debug {
		zerolog.SetGlobalLevel(zerolog.DebugLevel)
		log.Logger = log.Output(zerolog.ConsoleWriter{Out: os.Stderr})
	}

	ctx := context.Background()
	addr := fmt.Sprintf("0.0.0.0:%d", *serverPort)

	satelliteServer, err := server.NewServer(ctx, "tcp", addr, !*noAdvertise)
	if err != nil {
		log.Error().Err(err).Msg("Failed to create server")
		os.Exit(1)
	}

	streamer := microphone.NewStreamer(16000, 2, 1, 2048)
	err = streamer.InitStreamer()
	if err != nil {
		log.Error().Err(err).Msg("Failed to initialize microphone")
		os.Exit(1)
	}

	microWakeWord, err := microwakeword.FromBuiltin("okay_nabu", microwakeword.DefaultRefractory)
	if err != nil {
		log.Error().Err(err).Msg("Failed to load builtin model")
		return
	}

	stopMicroWakeWord, err := microwakeword.FromConfig("models/stop.json", microwakeword.DefaultRefractory)
	if err != nil {
		log.Error().Err(err).Msg("Failed to load stop model")
		return
	}

	// To keep it easy its the same as the timer, awake and done sounds
	// Audio from home assistant will the resampled into this format
	sampleRate := 44100
	channels := 2

	op := &oto.NewContextOptions{}
	op.SampleRate = sampleRate
	op.ChannelCount = channels
	op.Format = oto.FormatSignedInt16LE

	otoCtx, waitToBeReady, err := oto.NewContext(op)
	if err != nil {
		log.Error().Err(err).Msg("Failed to create audio context")
		os.Exit(1)
	}
	<-waitToBeReady

	satelliteServer.Run(func(conn net.Conn) protocol.Handler {
		log.Info().Str("addr", conn.RemoteAddr().String()).Msg("New connection received")

		err, handler := NewHandler(conn,
			otoCtx,
			sampleRate,
			channels,
			streamer,
			microWakeWord,
			stopMicroWakeWord,
			*playAwakeSound,
			*playDoneSound,
			*enableStopWakeWord,
		)

		if err != nil {
			log.Error().Err(err).Msg("Failed to create handler")
			return nil
		}

		return handler
	})

	err = satelliteServer.Close()
	if err != nil {
		log.Error().Err(err).Msg("Failed to close server")
		return
	}
}
