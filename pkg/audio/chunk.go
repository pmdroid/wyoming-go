package audio

import (
	"bytes"
	"io"
	"sync"
)

type ChunkReader struct {
	buffer      *bytes.Buffer
	mu          sync.Mutex
	closed      bool
	waitForData chan struct{}
}

func NewChunkReader() *ChunkReader {
	return &ChunkReader{
		buffer:      bytes.NewBuffer(nil),
		closed:      false,
		waitForData: make(chan struct{}, 1),
	}
}

func (cr *ChunkReader) Read(p []byte) (n int, err error) {
	cr.mu.Lock()
	for cr.buffer.Len() == 0 && !cr.closed {
		cr.mu.Unlock()
		<-cr.waitForData
		cr.mu.Lock()
	}

	if cr.buffer.Len() == 0 && cr.closed {
		cr.mu.Unlock()
		return 0, io.EOF
	}

	n, err = cr.buffer.Read(p)
	cr.mu.Unlock()
	return n, err
}

func (cr *ChunkReader) AddChunk(data []byte) {
	cr.mu.Lock()
	cr.buffer.Write(data)

	select {
	case cr.waitForData <- struct{}{}:
	default:
	}
	cr.mu.Unlock()
}

func (cr *ChunkReader) Close() {
	cr.mu.Lock()
	cr.closed = true

	select {
	case cr.waitForData <- struct{}{}:
	default:
	}
	cr.mu.Unlock()
}
