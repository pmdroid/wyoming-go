package client

import (
	"bufio"
	"context"
	"fmt"
	"github.com/pmdroid/wyoming-go/pkg/protocol"
	"net"
	"sync"
)

type Client struct {
	mu        sync.Mutex
	isRunning bool
	conn      net.Conn
	bufReader *bufio.Reader
}

func NewClient(ctx context.Context, network string, addressOrPath string) (*Client, error) {
	if network != "unix" && network != "tcp" {
		return nil, fmt.Errorf("only unix or tcp is supported")
	}

	var dialer net.Dialer
	conn, err := dialer.DialContext(ctx, network, addressOrPath)
	if err != nil {
		return nil, err
	}

	return &Client{
		conn:      conn,
		bufReader: bufio.NewReader(conn),
		isRunning: true,
	}, nil
}

func (c *Client) Close() error {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.isRunning = false
	if c.conn != nil {
		return c.conn.Close()
	}
	return nil
}

func (c *Client) Run(factory protocol.HandlerFactory) error {
	handler := factory(c.conn)
	err := handler.Run()
	if err != nil {
		fmt.Printf("Error running event handler: %v\n\n", err)
		return err
	}

	return nil
}
