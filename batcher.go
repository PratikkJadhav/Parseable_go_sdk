package parseable

import (
	"context"
	"sync"
	"time"
)

type Batcher struct {
	client        *Client
	stream        string
	buffer        []map[string]any
	mu            sync.Mutex
	maxSize       int           // flush when 100 logs pile up
	flushInterval time.Duration // or every 5 seconds
	stopCh        chan struct{}
}

func NewBatcher(client *Client, stream string, maxSize int, flushInterval time.Duration) *Batcher {

	b := &Batcher{
		client:        client,
		stream:        stream,
		maxSize:       maxSize,
		flushInterval: flushInterval,
		stopCh:        make(chan struct{}),
	}
	go func() {
		ticker := time.NewTicker(b.flushInterval)
		defer ticker.Stop()
		for {
			select {
			case <-ticker.C:
				b.Flush()
			case <-b.stopCh:
				b.Flush() // flush remaining logs before exit
				return
			}
		}
	}()

	return b
}

func (b *Batcher) Flush() {
	b.mu.Lock()
	logs := b.buffer

	b.buffer = make([]map[string]any, 0, b.maxSize)
	b.mu.Unlock()

	if len(logs) == 0 {
		return
	}

	b.client.InsertLogs(context.Background(), b.stream, logs)
}

func (b *Batcher) Add(log map[string]any) {
	b.mu.Lock()
	b.buffer = append(b.buffer, log)
	shouldFlush := len(b.buffer) >= b.maxSize
	b.mu.Unlock()

	if shouldFlush {
		b.Flush()
	}
}

func (b *Batcher) Stop() {
	b.stopCh <- struct{}{}
}
