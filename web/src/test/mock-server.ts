import { http, HttpResponse } from 'msw'
import { setupServer } from 'msw/node'
import type { 
  ApiResponse, TracesResponse, TraceDetailResponse, 
  SpansResponse, ProcessesResponse 
} from '../types'

const mockSpan = {
  trace_id: 'test-trace-1',
  span_id: 'test-span-1',
  parent_span_id: '',
  operation: 'GET /api/users',
  name: 'GET /api/users',
  type: 'internal',
  start_time: '2024-01-01T00:00:00Z',
  duration_ns: 1000000,
  tags: {},
  logs: [],
  extra: '',
}

const mockProcess = {
  id: 'proc-1',
  service_name: 'test-service',
  name: 'test-service',
  host: 'localhost',
  type: 'internal',
  tags: {},
  extra: '',
  created_at: '2024-01-01T00:00:00Z',
}

export const handlers = [
  http.get('*/api/traces', () => {
    const response: ApiResponse<TracesResponse> = {
      Data: {
        traces: [{ trace_id: 'test-trace-1', spans: [mockSpan] }],
        next_page_token: '',
      },
      ErrorMsg: '',
    }
    return HttpResponse.json(response)
  }),

  http.get('*/api/traces/:id', ({ params }) => {
    const response: ApiResponse<TraceDetailResponse> = {
      Data: {
        spans: [{ ...mockSpan, trace_id: params.id as string }],
      },
      ErrorMsg: '',
    }
    return HttpResponse.json(response)
  }),

  http.get('*/api/spans', () => {
    const response: ApiResponse<SpansResponse> = {
      Data: {
        spans: [mockSpan],
        next_page_token: '',
      },
      ErrorMsg: '',
    }
    return HttpResponse.json(response)
  }),

  http.get('*/api/processes', () => {
    const response: ApiResponse<ProcessesResponse> = {
      Data: {
        processes: [mockProcess],
        next_page_token: '',
      },
      ErrorMsg: '',
    }
    return HttpResponse.json(response)
  }),
]

export const server = setupServer(...handlers)
