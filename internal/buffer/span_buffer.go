package buffer

import (
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/MrSametBurgazoglu/tracer/models"
)

type Span interface {
	GetID() uuid.UUID
	GetTraceID() string
	GetSpanID() string
	GetParentSpanID() *string
	GetOperation() string
	GetName() *string
	GetSpanType() models.SpanType
	GetStartTime() time.Time
	GetDurationNs() int
	GetTags() map[string]any
	GetLogs() map[string]any
	GetExtra() map[string]any
	GetProcessID() uuid.UUID
	GetCreatedAt() time.Time
}

type BufferEntry struct {
	Span      Span
	ProcessID uuid.UUID
}

type SpanBuffer struct {
	mu            sync.Mutex
	spans         []BufferEntry
	flushInterval time.Duration
	maxSize       int
	onFlush       func([]BufferEntry) error
	stopCh        chan struct{}
	wg            sync.WaitGroup
	db            models.IDatabase
}

func NewSpanBuffer(db models.IDatabase, flushInterval time.Duration, maxSize int, onFlush func([]BufferEntry) error) *SpanBuffer {
	return &SpanBuffer{
		spans:         make([]BufferEntry, 0, maxSize),
		flushInterval: flushInterval,
		maxSize:       maxSize,
		onFlush:       onFlush,
		stopCh:        make(chan struct{}),
		db:            db,
	}
}

func (b *SpanBuffer) Start() {
	b.wg.Add(1)
	go func() {
		defer b.wg.Done()
		ticker := time.NewTicker(b.flushInterval)
		defer ticker.Stop()

		for {
			select {
			case <-ticker.C:
				b.Flush()
			case <-b.stopCh:
				return
			}
		}
	}()
}

func (b *SpanBuffer) Add(span Span, processID uuid.UUID) {
	b.mu.Lock()

	if len(b.spans) >= b.maxSize {
		b.mu.Unlock()
		b.Flush()
		b.mu.Lock()
	}

	b.spans = append(b.spans, BufferEntry{
		Span:      span,
		ProcessID: processID,
	})
	b.mu.Unlock()

	b.mu.Lock()
	if len(b.spans) >= b.maxSize {
		b.mu.Unlock()
		b.Flush()
	} else {
		b.mu.Unlock()
	}
}

func (b *SpanBuffer) Flush() error {
	b.mu.Lock()

	if len(b.spans) == 0 {
		b.mu.Unlock()
		return nil
	}

	batch := b.spans
	b.spans = make([]BufferEntry, 0, b.maxSize)
	b.mu.Unlock()

	err := b.onFlush(batch)
	if err != nil {
		b.mu.Lock()
		b.spans = append(batch, b.spans...)
		b.mu.Unlock()
		return err
	}

	return nil
}

func (b *SpanBuffer) Stop() {
	close(b.stopCh)
	b.wg.Wait()
	b.Flush()
}
