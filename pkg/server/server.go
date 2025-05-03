package server

import (
	"context"
	"fmt"
	"github.com/pmdroid/wyoming-go/pkg/protocol"
	"github.com/pmdroid/wyoming-go/pkg/zeroconf"
	"github.com/rs/zerolog/log"
	"net"
	"net/url"
	"strconv"
	"sync"
)

type Server struct {
	advertiser *zeroconf.Advertiser
	listener   net.Listener
	ctx        context.Context
	cancel     context.CancelFunc
	wg         sync.WaitGroup
}

func NewServer(ctx context.Context, network string, addressOrPath string, advertise bool) (*Server, error) {
	if network != "tcp" {
		return nil, fmt.Errorf("only tcp is supported")
	}

	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	listener, err := net.Listen("tcp", addressOrPath)
	if err != nil {
		return nil, fmt.Errorf("failed to start listener on %s:%s", network, addressOrPath)
	}

	log.Debug().Str("network", network).Str("addressOrPath", addressOrPath).Msg("Started server")

	if advertise {
		parsedUrl, err := url.Parse(fmt.Sprintf("%s://%s", network, addressOrPath))
		if err != nil {
			return nil, err
		}

		port, err := strconv.Atoi(parsedUrl.Port())
		if err != nil {
			return nil, fmt.Errorf("invalid port number in address: %w", err)
		}

		advertiser := zeroconf.NewZeroconfAdvertiser(port)
		if err := advertiser.RegisterServer(ctx); err != nil {
			err := listener.Close()
			if err != nil {
				return nil, err
			}

			return nil, fmt.Errorf("failed to register mDNS service: %w", err)
		}

		return &Server{
			ctx:        ctx,
			cancel:     cancel,
			listener:   listener,
			advertiser: advertiser,
		}, nil
	}

	return &Server{
		ctx:      ctx,
		cancel:   cancel,
		listener: listener,
	}, nil
}

func (s *Server) Close() error {
	if s.advertiser != nil {
		s.advertiser.Shutdown()
	}

	err := s.listener.Close()
	if err != nil {
		return err
	}

	return nil
}

func (s *Server) Run(factory protocol.HandlerFactory) {
	for {
		conn, err := s.listener.Accept()
		if err != nil {
			select {
			case <-s.ctx.Done():
				// Server is shutting down, expected error
				break
			default:
				log.Error().Err(err).Msg("Failed to accept connection")
				continue
			}
		}

		handler := factory(conn)
		if handler == nil {
			err := conn.Close()
			if err != nil {
				log.Error().Err(err).Msg("Failed to close connection")
				return
			}
			break
		}

		err = handler.Run()
		if err != nil {
			log.Error().Err(err).Msg("Failed to create factory")
			break
		}
	}
}
