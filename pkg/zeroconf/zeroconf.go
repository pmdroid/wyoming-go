package zeroconf

import (
	"context"
	"fmt"
	"github.com/grandcat/zeroconf"
	"github.com/rs/zerolog/log"
)

type Advertiser struct {
	server *zeroconf.Server
	port   int
}

func NewZeroconfAdvertiser(port int) *Advertiser {
	return &Advertiser{
		port: port,
	}
}

func (a *Advertiser) RegisterServer(ctx context.Context) error {
	log.
		Debug().
		Int("port", a.port).
		Msg("Advertising Server")

	var err error
	a.server, err = zeroconf.Register(
		"satellite-go-3",
		"_wyoming._tcp",
		"local.",
		a.port,
		nil,
		nil,
	)

	if err != nil {
		return fmt.Errorf("failed to register zeroconf service: %w", err)
	}
	return nil
}

func (a *Advertiser) Shutdown() {
	if a.server != nil {
		a.server.Shutdown()
		a.server = nil
	}
}
