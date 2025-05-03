package protocol

import (
	"bufio"
	"net"
	"sync"
)

type Handler interface {
	Run() error
}
type HandlerFactory func(conn net.Conn) Handler

type EventHandler struct {
	reader     *bufio.Reader
	writer     net.Conn
	conn       net.Conn
	isRunning  bool
	mutex      sync.Mutex
	disconnect func() error
}

func NewEventHandler(conn net.Conn) *EventHandler {
	return &EventHandler{
		reader:     bufio.NewReader(conn),
		writer:     conn,
		conn:       conn,
		isRunning:  false,
		disconnect: func() error { return nil },
	}
}

func (h *EventHandler) ReadEvent() (*Event, error) {
	return ReadEvent(h.reader)
}

func (h *EventHandler) WriteEvent(event BaseEvent) error {
	data, err := event.ToEvent()
	if err != nil {
		return err
	}

	return WriteEvent(h.writer, data)
}

func (h *EventHandler) Disconnect() error {
	h.mutex.Lock()
	defer h.mutex.Unlock()

	if h.isRunning {
		h.isRunning = false
		return h.disconnect()
	}
	return nil
}

func (h *EventHandler) SetDisconnectHandler(disconnect func() error) {
	h.mutex.Lock()
	defer h.mutex.Unlock()
	h.disconnect = disconnect
}

func (h *EventHandler) Stop() error {
	h.mutex.Lock()
	h.isRunning = false
	h.mutex.Unlock()

	return h.conn.Close()
}
