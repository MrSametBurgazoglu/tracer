package buffer

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/MrSametBurgazoglu/enterprise/client"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/MrSametBurgazoglu/tracer/models"
	"github.com/stretchr/testify/assert"
)

type mockSpan struct {
	id         uuid.UUID
	traceID    string
	spanID     string
	parentID   *string
	operation  string
	name       *string
	spanType   models.SpanType
	startTime  time.Time
	durationNs int
	tags       map[string]any
	logs       map[string]any
	extra      map[string]any
	processID  uuid.UUID
	createdAt  time.Time
}

func (m *mockSpan) GetID() uuid.UUID {
	return m.id
}

func (m *mockSpan) GetTraceID() string {
	return m.traceID
}

func (m *mockSpan) GetSpanID() string {
	return m.spanID
}

func (m *mockSpan) GetParentSpanID() *string {
	return m.parentID
}

func (m *mockSpan) GetOperation() string {
	return m.operation
}

func (m *mockSpan) GetName() *string {
	return m.name
}

func (m *mockSpan) GetSpanType() models.SpanType {
	return m.spanType
}

func (m *mockSpan) GetStartTime() time.Time {
	return m.startTime
}

func (m *mockSpan) GetDurationNs() int {
	return m.durationNs
}

func (m *mockSpan) GetTags() map[string]any {
	return m.tags
}

func (m *mockSpan) GetLogs() map[string]any {
	return m.logs
}

func (m *mockSpan) GetExtra() map[string]any {
	return m.extra
}

func (m *mockSpan) GetProcessID() uuid.UUID {
	return m.processID
}

func (m *mockSpan) GetCreatedAt() time.Time {
	return m.createdAt
}

func newMockSpan() Span {
	return &mockSpan{
		id:         uuid.New(),
		traceID:    "trace-123",
		spanID:     "span-123",
		operation:  "test-operation",
		spanType:   models.SpanTypeInternal,
		startTime:  time.Now(),
		durationNs: 100,
		processID:  uuid.New(),
		createdAt:  time.Now(),
	}
}

func TestSpanBuffer_NewSpanBuffer(t *testing.T) {
	db := &mockDB{}
	onFlush := func(entries []bufferEntry) error { return nil }

	buffer := NewSpanBuffer(db, 5*time.Second, 100, onFlush)

	assert.NotNil(t, buffer)
	assert.Equal(t, 5*time.Second, buffer.flushInterval)
	assert.Equal(t, 100, buffer.maxSize)
	assert.NotNil(t, buffer.onFlush)
	assert.Equal(t, db, buffer.db)
	assert.NotNil(t, buffer.stopCh)
	assert.Empty(t, buffer.spans)
}

func TestSpanBuffer_EmptyFlush(t *testing.T) {
	db := &mockDB{}
	onFlush := func(entries []bufferEntry) error { return nil }

	buffer := NewSpanBuffer(db, 5*time.Second, 100, onFlush)

	err := buffer.Flush()
	assert.NoError(t, err)
}

func TestSpanBuffer_AutoFlushWhenMaxSizeReached(t *testing.T) {
	db := &mockDB{}
	var flushedEntries []bufferEntry
	onFlush := func(entries []bufferEntry) error {
		flushedEntries = append(flushedEntries, entries...)
		return nil
	}

	buffer := NewSpanBuffer(db, 1*time.Hour, 3, onFlush)

	span1 := newMockSpan()
	span2 := newMockSpan()
	span3 := newMockSpan()
	processID := uuid.New()

	buffer.Add(span1, processID)
	buffer.Add(span2, processID)
	buffer.Add(span3, processID)

	assert.Len(t, flushedEntries, 3)
	assert.Equal(t, span1, flushedEntries[0].span)
	assert.Equal(t, span2, flushedEntries[1].span)
	assert.Equal(t, span3, flushedEntries[2].span)
}

func TestSpanBuffer_StopFlushesRemaining(t *testing.T) {
	db := &mockDB{}
	var flushedEntries []bufferEntry
	onFlush := func(entries []bufferEntry) error {
		flushedEntries = append(flushedEntries, entries...)
		return nil
	}

	buffer := NewSpanBuffer(db, 1*time.Hour, 100, onFlush)
	buffer.Start()

	span1 := newMockSpan()
	span2 := newMockSpan()
	processID := uuid.New()

	buffer.Add(span1, processID)
	buffer.Add(span2, processID)

	time.Sleep(100 * time.Millisecond)
	buffer.Stop()

	assert.Len(t, flushedEntries, 2)
	assert.Equal(t, span1, flushedEntries[0].span)
	assert.Equal(t, span2, flushedEntries[1].span)
}

func TestSpanBuffer_ConcurrentAdds(t *testing.T) {
	db := &mockDB{}
	var mu sync.Mutex
	var flushedEntries []bufferEntry
	onFlush := func(entries []bufferEntry) error {
		mu.Lock()
		flushedEntries = append(flushedEntries, entries...)
		mu.Unlock()
		return nil
	}

	buffer := NewSpanBuffer(db, 1*time.Hour, 50, onFlush)
	processID := uuid.New()

	var wg sync.WaitGroup
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 5; j++ {
				span := newMockSpan()
				buffer.Add(span, processID)
			}
		}()
	}
	wg.Wait()

	assert.Len(t, flushedEntries, 50)
}

func TestSpanBuffer_OnFlushCallbackReceivesCorrectEntries(t *testing.T) {
	db := &mockDB{}
	var receivedEntries []bufferEntry
	onFlush := func(entries []bufferEntry) error {
		receivedEntries = entries
		return nil
	}

	buffer := NewSpanBuffer(db, 1*time.Hour, 100, onFlush)

	span1 := newMockSpan()
	span2 := newMockSpan()
	processID1 := uuid.New()
	processID2 := uuid.New()

	buffer.Add(span1, processID1)
	buffer.Add(span2, processID2)
	buffer.Flush()

	assert.Len(t, receivedEntries, 2)
	assert.Equal(t, span1, receivedEntries[0].span)
	assert.Equal(t, processID1, receivedEntries[0].processID)
	assert.Equal(t, span2, receivedEntries[1].span)
	assert.Equal(t, processID2, receivedEntries[1].processID)
}

func TestSpanBuffer_OnFlushFailureReaddsEntries(t *testing.T) {
	db := &mockDB{}
	callCount := 0
	onFlush := func(entries []bufferEntry) error {
		callCount++
		if callCount == 1 {
			return assert.AnError
		}
		return nil
	}

	buffer := NewSpanBuffer(db, 1*time.Hour, 100, onFlush)

	span := newMockSpan()
	processID := uuid.New()

	buffer.Add(span, processID)

	err := buffer.Flush()
	assert.Error(t, err)
	assert.Equal(t, 1, callCount)

	buffer.mu.Lock()
	assert.Len(t, buffer.spans, 1)
	buffer.mu.Unlock()

	err = buffer.Flush()
	assert.NoError(t, err)
	assert.Equal(t, 2, callCount)
}

func TestSpanBuffer_PeriodicFlush(t *testing.T) {
	db := &mockDB{}
	var flushedEntries []bufferEntry
	var mu sync.Mutex
	onFlush := func(entries []bufferEntry) error {
		mu.Lock()
		flushedEntries = append(flushedEntries, entries...)
		mu.Unlock()
		return nil
	}

	buffer := NewSpanBuffer(db, 100*time.Millisecond, 100, onFlush)
	buffer.Start()

	span := newMockSpan()
	processID := uuid.New()

	buffer.Add(span, processID)

	time.Sleep(250 * time.Millisecond)

	mu.Lock()
	assert.Len(t, flushedEntries, 1)
	mu.Unlock()

	buffer.Stop()
}

type mockDB struct{}

func (m *mockDB) Ping(ctx context.Context) error {
	return nil
}

func (m *mockDB) NewTransaction(ctx context.Context, options ...pgx.TxOptions) (client.DatabaseTransactionClient, error) {
	return nil, nil
}

func (m *mockDB) Exit() {}

func (m *mockDB) Exec(ctx context.Context, sql string, arguments ...any) (pgconn.CommandTag, error) {
	return pgconn.CommandTag{}, nil
}

func (m *mockDB) Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error) {
	return nil, nil
}

func (m *mockDB) QueryRow(ctx context.Context, sql string, args ...any) pgx.Row {
	return nil
}
