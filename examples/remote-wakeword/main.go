package main

import (
	"context"
	"flag"
	"fmt"
	"github.com/pmdroid/wyoming-go/pkg/protocol"
	"github.com/pmdroid/wyoming-go/pkg/server"
	"github.com/rs/zerolog/log"
	"net"
	"os"
)

func main() {
	port := flag.Int("port", 12222, "Port the server run on")

	ctx := context.Background()
	addr := fmt.Sprintf("0.0.0.0:%d", *port)
	satelliteServer, err := server.NewServer(ctx, "tcp", addr, false)
	if err != nil {
		log.Error().Err(err).Msg("Failed to create server")
		os.Exit(1)
	}

	satelliteServer.Run(func(conn net.Conn) protocol.Handler {
		return NewHandler(conn)
	})

	err = satelliteServer.Close()
	if err != nil {
		log.Error().Err(err).Msg("Failed to close server")
		return
	}
}
