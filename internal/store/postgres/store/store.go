package store

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/MrSametBurgazoglu/enterprise/client"
	"github.com/MrSametBurgazoglu/tracer/models"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

type SpanModel interface {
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

type ProcessModel interface {
	GetID() uuid.UUID
	GetServiceName() string
	GetName() *string
	GetHost() string
	GetProcessType() models.ProcessType
	GetTags() map[string]any
	GetExtra() map[string]any
	GetCreatedAt() time.Time
}

type Store interface {
	GetClient() client.DatabaseClient
	Exit()

	GetSpansByTraceID(ctx context.Context, traceID string) ([]SpanModel, error)
	ListTraceIDs(ctx context.Context, serviceName, operationName, traceType string, startTime, endTime string, sortBy, sortOrder string, pageSize, offset int) ([]string, error)
	GetSpanBySpanID(ctx context.Context, spanID string) (SpanModel, error)
	ListSpans(ctx context.Context, serviceName, spanType, operation, sortBy, sortOrder string, pageSize, offset int) ([]SpanModel, error)
	GetProcessByID(ctx context.Context, processID uuid.UUID) (ProcessModel, error)
	GetProcessByServiceName(ctx context.Context, serviceName string) (ProcessModel, error)
	ListProcesses(ctx context.Context, pageSize, offset int) ([]ProcessModel, error)
}

type store struct {
	client models.IDatabase
}

func NewStore(dbURL string) (Store, error) {
	db, err := models.NewDB(&models.Options{Url: dbURL})
	if err != nil {
		return nil, fmt.Errorf("unable to create connection pool: %w", err)
	}

	return &store{
		client: db,
	}, nil
}

func (s *store) GetClient() client.DatabaseClient {
	return s.client
}

func (s *store) Exit() {
	s.client.Exit()
}

var _ Store = (*store)(nil)

func (s *store) GetSpansByTraceID(ctx context.Context, traceID string) ([]SpanModel, error) {
	spanList := models.NewspanList(ctx, s.client)
	spanList.Where(spanList.IsTraceIDEqual(traceID))
	if err := spanList.List(); err != nil {
		if errors.Is(err, client.NotFoundError) {
			return []SpanModel{}, nil
		}
		return nil, err
	}

	result := make([]SpanModel, len(spanList.Items))
	for i, item := range spanList.Items {
		result[i] = item
	}
	return result, nil
}

func (s *store) ListTraceIDs(ctx context.Context, serviceName, operationName, traceType string, startTime, endTime string, sortBy, sortOrder string, pageSize, offset int) ([]string, error) {
	query := "SELECT s.trace_id FROM span s"
	joinProcess := false
	whereParts := []string{}
	args := pgx.NamedArgs{}

	if serviceName != "" {
		joinProcess = true
		whereParts = append(whereParts, "p.service_name = @service_name")
		args["service_name"] = serviceName
	}

	if operationName != "" {
		whereParts = append(whereParts, "s.operation = @operation")
		args["operation"] = operationName
	}

	if traceType != "" {
		joinProcess = true
		whereParts = append(whereParts, "p.process_type = @process_type")
		args["process_type"] = traceType
	}

	if startTime != "" {
		if t, err := time.Parse(time.RFC3339, startTime); err == nil {
			whereParts = append(whereParts, "s.start_time >= @start_time")
			args["start_time"] = t
		}
	}

	if endTime != "" {
		if t, err := time.Parse(time.RFC3339, endTime); err == nil {
			whereParts = append(whereParts, "s.start_time <= @end_time")
			args["end_time"] = t
		}
	}

	if len(whereParts) == 0 {
		whereParts = append(whereParts, "s.trace_id != ''")
	}

	if joinProcess {
		query += " JOIN process p ON s.process_id = p.id"
	}
	query += " WHERE " + strings.Join(whereParts, " AND ")

	query += " GROUP BY s.trace_id"

	if sortBy == "duration" {
		query += " ORDER BY MIN(s.duration_ns)"
	} else {
		query += " ORDER BY MIN(s.start_time)"
	}

	if sortOrder == "asc" {
		query += " ASC"
	} else {
		query += " DESC"
	}

	query += " LIMIT @limit OFFSET @offset"
	args["limit"] = pageSize
	args["offset"] = offset

	rows, err := s.client.Query(ctx, query, args)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var traceIDs []string
	for rows.Next() {
		var traceID string
		if err := rows.Scan(&traceID); err != nil {
			return nil, err
		}
		traceIDs = append(traceIDs, traceID)
	}

	if traceIDs == nil {
		traceIDs = []string{}
	}

	return traceIDs, nil
}

func (s *store) GetSpanBySpanID(ctx context.Context, spanID string) (SpanModel, error) {
	span := models.Newspan(ctx, s.client)
	span.Where(span.IsSpanIDEqual(spanID))
	if err := span.Get(); err != nil {
		return nil, err
	}
	return span, nil
}

func (s *store) GetProcessByID(ctx context.Context, processID uuid.UUID) (ProcessModel, error) {
	process := models.Newprocess(ctx, s.client)
	process.Where(process.IsIDEqual(processID))
	if err := process.Get(); err != nil {
		return nil, err
	}
	return process, nil
}

func (s *store) GetProcessByServiceName(ctx context.Context, serviceName string) (ProcessModel, error) {
	processList := models.NewprocessList(ctx, s.client)
	processList.Where(processList.IsServiceNameEqual(serviceName))
	if err := processList.List(); err != nil {
		if errors.Is(err, client.NotFoundError) {
			return nil, nil
		}
		return nil, err
	}
	if len(processList.Items) > 0 {
		return processList.Items[0], nil
	}
	return nil, nil
}

func (s *store) ListProcesses(ctx context.Context, pageSize, offset int) ([]ProcessModel, error) {
	processList := models.NewprocessList(ctx, s.client)
	processList.Where(processList.IsServiceNameNotEqual("____never_match____"))
	processList.ORWhere(processList.IsServiceNameEqual(""))
	processList.Paging(offset, pageSize)
	processList.OrderDesc("created_at")

	if err := processList.List(); err != nil {
		if errors.Is(err, client.NotFoundError) {
			return []ProcessModel{}, nil
		}
		return nil, err
	}

	result := make([]ProcessModel, len(processList.Items))
	for i, item := range processList.Items {
		result[i] = item
	}
	return result, nil
}

func (s *store) ListSpans(ctx context.Context, serviceName, spanType, operation, sortBy, sortOrder string, pageSize, offset int) ([]SpanModel, error) {
	spanList := models.NewspanList(ctx, s.client)

	hasFilter := false

	if serviceName != "" {
		hasFilter = true
		processList := models.NewprocessList(ctx, s.client)
		processList.Where(processList.IsServiceNameEqual(serviceName))
		if err := processList.List(); err != nil {
			if !errors.Is(err, client.NotFoundError) {
				return nil, err
			}
		}
		if len(processList.Items) > 0 {
			spanList.Where(spanList.IsProcessIDEqual(processList.Items[0].GetID()))
		}
	}

	if spanType != "" {
		hasFilter = true
		spanList.Where(spanList.IsSpanTypeEqual(models.SpanType(spanType)))
	}

	if operation != "" {
		hasFilter = true
		spanList.Where(spanList.IsOperationEqual(operation))
	}

	if !hasFilter {
		spanList.Where(spanList.IsTraceIDNotEqual(""))
	}

	spanList.Paging(offset, pageSize)

	orderField := "start_time"
	if sortBy == "duration" {
		orderField = "duration_ns"
	}

	if sortOrder == "asc" {
		spanList.Order(orderField + " ASC")
	} else {
		spanList.OrderDesc(orderField)
	}

	if err := spanList.List(); err != nil {
		if errors.Is(err, client.NotFoundError) {
			return []SpanModel{}, nil
		}
		return nil, err
	}

	result := make([]SpanModel, len(spanList.Items))
	for i, item := range spanList.Items {
		result[i] = item
	}
	return result, nil
}
