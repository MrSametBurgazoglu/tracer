package service

import (
	"context"

	"github.com/MrSametBurgazoglu/tracer/gen/tracerv1"
	"github.com/MrSametBurgazoglu/tracer/internal/models"
	postgresStore "github.com/MrSametBurgazoglu/tracer/internal/store/postgres/store"
	"github.com/MrSametBurgazoglu/tracer/pkg/cache"
	"github.com/MrSametBurgazoglu/tracer/pkg/common"
)

type Service interface {
	ListTraces(ctx context.Context, req *models.ListTracesRequest) (*models.ListTracesResponse, *common.ErrorResponse)
	GetTrace(ctx context.Context, req *models.GetTraceRequest) (*models.GetTraceResponse, *common.ErrorResponse)
	GetSpan(ctx context.Context, req *models.GetSpanRequest) (*models.GetSpanResponse, *common.ErrorResponse)
	ListSpans(ctx context.Context, req *models.ListSpansRequest) (*models.ListSpansResponse, *common.ErrorResponse)
	ListProcesses(ctx context.Context, req *models.ListProcessesRequest) (*models.ListProcessesResponse, *common.ErrorResponse)
	GetProcess(ctx context.Context, req *models.GetProcessRequest) (*models.GetProcessResponse, *common.ErrorResponse)
	ReportSpans(ctx context.Context, protoSpans []*tracerv1.Span, process *tracerv1.Process) (int32, error)
	RegisterProcess(ctx context.Context, protoProcess *tracerv1.Process) (string, error)
}

type service struct {
	store postgresStore.Store
	cache *cache.Cache
}

func InitService(store postgresStore.Store, c *cache.Cache) Service {
	return &service{
		store: store,
		cache: c,
	}
}
