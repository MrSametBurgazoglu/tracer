package client

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"sync"
	"time"

	"github.com/MrSametBurgazoglu/tracer/gen/tracerv1"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
)

type Reporter struct {
	config *Config
	client tracerv1.IngestServiceClient
	conn   *grpc.ClientConn
	buffer []*Span
	mu     sync.Mutex
	done   chan struct{}
	wg     sync.WaitGroup
}

func NewReporter(config *Config) (*Reporter, error) {
	if config.FlushInterval <= 0 {
		config.FlushInterval = 5 * time.Second
	}
	if config.BatchSize <= 0 {
		config.BatchSize = 100
	}
	if config.MaxBufferSize <= 0 {
		config.MaxBufferSize = 10000
	}

	conn, err := grpc.NewClient(config.ServerAddr,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create gRPC connection: %w", err)
	}

	r := &Reporter{
		config: config,
		client: tracerv1.NewIngestServiceClient(conn),
		conn:   conn,
		buffer: make([]*Span, 0),
		done:   make(chan struct{}),
	}

	r.wg.Add(1)
	go r.flushLoop()

	return r, nil
}

func (r *Reporter) Add(span *Span) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if len(r.buffer) >= r.config.MaxBufferSize {
		// Drop oldest span
		r.buffer = r.buffer[1:]
		log.Printf("reporter: buffer full, dropped oldest span (max=%d)", r.config.MaxBufferSize)
	}

	r.buffer = append(r.buffer, span)

	if len(r.buffer) >= r.config.BatchSize {
		go r.Flush()
	}
}

func (r *Reporter) Flush() error {
	r.mu.Lock()
	if len(r.buffer) == 0 {
		r.mu.Unlock()
		return nil
	}
	batch := r.buffer
	r.buffer = make([]*Span, 0, r.config.BatchSize)
	r.mu.Unlock()

	// Convert spans to proto
	protoSpans := make([]*tracerv1.Span, 0, len(batch))
	for _, span := range batch {
		protoSpans = append(protoSpans, span.ToProto())
	}

	// Create process info from config
	extra := r.config.Extra
	if extra == nil {
		extra = map[string]interface{}{}
	}
	extraBytes, _ := json.Marshal(extra)

	process := &tracerv1.Process{
		ServiceName: r.config.ServiceName,
		Name:        r.config.Name,
		Host:        r.config.Host,
		Type:        processTypeToProto(r.config.ProcessType),
		Tags:        r.config.Tags,
		Extra:       string(extraBytes),
	}

	req := &tracerv1.ReportSpansRequest{
		Process: process,
		Spans:   protoSpans,
	}

	// Send with retry
	ctx := metadata.AppendToOutgoingContext(context.Background(), "x-api-key", r.config.APIKey)

	var lastErr error
	for attempt := 0; attempt < 4; attempt++ {
		if attempt > 0 {
			time.Sleep(time.Duration(1<<(attempt-1)) * time.Second) // 1s, 2s, 4s
		}
		_, err := r.client.ReportSpans(ctx, req)
		if err == nil {
			return nil
		}
		lastErr = err
	}

	log.Printf("reporter: failed to send %d spans after 3 retries: %v", len(batch), lastErr)
	return lastErr
}

func (r *Reporter) Close() error {
	close(r.done)
	r.Flush()
	r.wg.Wait()
	return r.conn.Close()
}

func (r *Reporter) flushLoop() {
	defer r.wg.Done()
	ticker := time.NewTicker(r.config.FlushInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			r.Flush()
		case <-r.done:
			return
		}
	}
}

func processTypeToProto(t ProcessType) tracerv1.ProcessType {
	switch t {
	case ProcessTypeEndpoint:
		return tracerv1.ProcessType_PROCESS_TYPE_ENDPOINT
	default:
		return tracerv1.ProcessType_PROCESS_TYPE_INTERNAL
	}
}
