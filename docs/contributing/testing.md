# Testing

This guide covers testing strategies and best practices for Tracer.

## Overview

Tracer uses a comprehensive testing approach:

- **Unit Tests** — Test individual functions and methods
- **Integration Tests** — Test component interactions
- **End-to-End Tests** — Test complete workflows
- **Frontend Tests** — Test React components and user interactions

## Go Testing

### Running Tests

Run all tests:

```bash
go test ./...
```

Run tests with coverage:

```bash
go test ./... -coverprofile=coverage.out
go tool cover -html=coverage.out
```

Run tests with race detection:

```bash
go test ./... -race
```

Run tests with verbose output:

```bash
go test ./... -v
```

Run tests for a specific package:

```bash
go test ./client/...
go test ./internal/service/...
```

Run a specific test:

```bash
go test -v -run TestSpanFinish ./client/...
```

### Writing Unit Tests

Create a test file alongside your source code:

```go
// client/span_test.go
package client

import (
    "testing"
    "time"
)

func TestSpanFinish(t *testing.T) {
    tracer, _ := NewTracer(DefaultConfig())
    defer tracer.Close()

    span := tracer.StartDatabaseSpan("postgresql", "SELECT * FROM users")
    time.Sleep(10 * time.Millisecond)

    span.Finish()

    if span.duration == 0 {
        t.Error("Duration should be set after finish")
    }

    if !span.finished {
        t.Error("Span should be finished")
    }
}

func TestSpanSetTag(t *testing.T) {
    tracer, _ := NewTracer(DefaultConfig())
    defer tracer.Close()

    span := tracer.StartDatabaseSpan("postgresql", "SELECT * FROM users")
    span.SetTag("key", "value")

    if span.tags["key"] != "value" {
        t.Errorf("Expected tag value 'value', got '%s'", span.tags["key"])
    }
}
```

### Table-Driven Tests

Use table-driven tests for multiple test cases:

```go
func TestSpanTypeToProto(t *testing.T) {
    tests := []struct {
        name     string
        spanType SpanType
        expected tracerv1.SpanType
    }{
        {
            name:     "database span",
            spanType: SpanTypeDatabase,
            expected: tracerv1.SpanType_SPAN_TYPE_DATABASE,
        },
        {
            name:     "internal service span",
            spanType: SpanTypeInternalService,
            expected: tracerv1.SpanType_SPAN_TYPE_INTERNAL_SERVICE,
        },
        {
            name:     "unknown span",
            spanType: SpanType("unknown"),
            expected: tracerv1.SpanType_SPAN_TYPE_INTERNAL,
        },
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            result := spanTypeToProto(tt.spanType)
            if result != tt.expected {
                t.Errorf("Expected %v, got %v", tt.expected, result)
            }
        })
    }
}
```

### Test Doubles

#### Mocks

Use interfaces and mocks for testing:

```go
// Define an interface
type Store interface {
    GetSpans(ctx context.Context, traceID string) ([]Span, error)
}

// Create a mock
type MockStore struct {
    GetSpansFunc func(ctx context.Context, traceID string) ([]Span, error)
}

func (m *MockStore) GetSpans(ctx context.Context, traceID string) ([]Span, error) {
    return m.GetSpansFunc(ctx, traceID)
}

// Use in tests
func TestServiceGetTrace(t *testing.T) {
    mockStore := &MockStore{
        GetSpansFunc: func(ctx context.Context, traceID string) ([]Span, error) {
            return []Span{
                {SpanID: "span-1"},
                {SpanID: "span-2"},
            }, nil
        },
    }

    service := NewService(mockStore)
    spans, err := service.GetTrace(context.Background(), "trace-123")

    if err != nil {
        t.Fatalf("Expected no error, got %v", err)
    }

    if len(spans) != 2 {
        t.Errorf("Expected 2 spans, got %d", len(spans))
    }
}
```

#### Fakes

Create simple fake implementations:

```go
type FakeCache struct {
    data map[string]interface{}
}

func NewFakeCache() *FakeCache {
    return &FakeCache{
        data: make(map[string]interface{}),
    }
}

func (f *FakeCache) Get(key string) (interface{}, bool) {
    val, ok := f.data[key]
    return val, ok
}

func (f *FakeCache) Set(key string, value interface{}) {
    f.data[key] = value
}

func (f *FakeCache) Delete(key string) {
    delete(f.data, key)
}
```

### Integration Tests

Test component interactions:

```go
func TestServiceIntegration(t *testing.T) {
    // Set up test database
    db, err := sql.Open("test-driver", "test-dsn")
    if err != nil {
        t.Fatal(err)
    }
    defer db.Close()

    // Create store
    store := NewStore(db)

    // Create cache
    cache := NewFakeCache()

    // Create service
    service := NewService(store, cache)

    // Test the service
    span := &Span{
        TraceID:   "trace-123",
        SpanID:    "span-456",
        Operation: "TestOperation",
    }

    err = service.ReportSpan(context.Background(), span)
    if err != nil {
        t.Fatalf("Failed to report span: %v", err)
    }

    // Verify span was stored
    retrieved, err := store.GetSpan(context.Background(), "span-456")
    if err != nil {
        t.Fatalf("Failed to retrieve span: %v", err)
    }

    if retrieved.SpanID != span.SpanID {
        t.Errorf("Expected span ID %s, got %s", span.SpanID, retrieved.SpanID)
    }
}
```

### Test Configuration

Create a test configuration:

```go
func TestConfig(t *testing.T) {
    tests := []struct {
        name    string
        config  *Config
        wantErr bool
    }{
        {
            name: "valid config",
            config: &Config{
                ServiceName: "test-service",
                ServerAddr:  "localhost:4317",
                BatchSize:   100,
            },
            wantErr: false,
        },
        {
            name: "empty service name",
            config: &Config{
                ServiceName: "",
                ServerAddr:  "localhost:4317",
                BatchSize:   100,
            },
            wantErr: true,
        },
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            _, err := NewTracer(tt.config)
            if (err != nil) != tt.wantErr {
                t.Errorf("NewTracer() error = %v, wantErr %v", err, tt.wantErr)
            }
        })
    }
}
```

## Frontend Testing

### Running Tests

Run all tests:

```bash
cd web
npm test
```

Run tests in watch mode:

```bash
cd web
npm run test:watch
```

Run tests with coverage:

```bash
cd web
npm run test:coverage
```

Run tests for a specific file:

```bash
cd web
npm test -- SpanList.test.tsx
```

### Writing Component Tests

Use Vitest to test React components:

```typescript
// web/src/components/SpanList.test.tsx
import { describe, it, expect } from 'vitest'
import { render, screen } from '@testing-library/react'
import SpanList from './SpanList'

describe('SpanList', () => {
  const mockSpans = [
    {
      span_id: 'span-1',
      operation: 'DatabaseQuery',
      type: 'database',
      start_time: '2026-04-19T10:00:00Z',
      duration_ns: 5000000,
      tags: { 'db.system': 'postgresql' },
    },
  ]

  it('renders span list', () => {
    render(<SpanList spans={mockSpans} />)
    expect(screen.getByText('DatabaseQuery')).toBeInTheDocument()
  })

  it('renders span type badge', () => {
    render(<SpanList spans={mockSpans} />)
    expect(screen.getByText('database')).toBeInTheDocument()
  })

  it('filters spans by type', () => {
    render(<SpanList spans={mockSpans} filterType="database" />)
    expect(screen.getByText('DatabaseQuery')).toBeInTheDocument()
  })
})
```

### Testing Hooks

Test custom React hooks:

```typescript
// web/src/hooks/useSpans.test.ts
import { describe, it, expect, vi } from 'vitest'
import { renderHook, waitFor } from '@testing-library/react'
import { useSpans } from './useSpans'

describe('useSpans', () => {
  it('fetches spans on mount', async () => {
    const { result } = renderHook(() => useSpans())

    await waitFor(() => {
      expect(result.current.spans).toBeDefined()
    })
  })

  it('handles loading state', () => {
    const { result } = renderHook(() => useSpans())
    expect(result.current.loading).toBe(true)
  })

  it('handles error state', async () => {
    global.fetch = vi.fn(() =>
      Promise.reject(new Error('Failed to fetch'))
    )

    const { result } = renderHook(() => useSpans())

    await waitFor(() => {
      expect(result.current.error).toBeTruthy()
    })
  })
})
```

### Integration Tests

Test complete user flows:

```typescript
// web/src/pages/TraceView.test.tsx
import { describe, it, expect, vi } from 'vitest'
import { render, screen, waitFor } from '@testing-library/react'
import { BrowserRouter } from 'react-router-dom'
import TraceView from './TraceView'

// Mock API calls
vi.mock('../lib/api', () => ({
  getTrace: vi.fn(() => Promise.resolve({ spans: [] })),
}))

describe('TraceView', () => {
  it('loads trace data on mount', async () => {
    render(
      <BrowserRouter>
        <TraceView traceId="trace-123" />
      </BrowserRouter>
    )

    await waitFor(() => {
      expect(screen.getByText('Trace Details')).toBeInTheDocument()
    })
  })

  it('displays loading state', () => {
    render(
      <BrowserRouter>
        <TraceView traceId="trace-123" />
      </BrowserRouter>
    )

    expect(screen.getByText('Loading...')).toBeInTheDocument()
  })

  it('displays error message on failure', async () => {
    vi.mocked(getTrace).mockRejectedValue(new Error('Failed to load trace'))

    render(
      <BrowserRouter>
        <TraceView traceId="trace-123" />
      </BrowserRouter>
    )

    await waitFor(() => {
      expect(screen.getByText(/Failed to load trace/)).toBeInTheDocument()
    })
  })
})
```

## End-to-End Tests

### Setting Up E2E Tests

Use Playwright for end-to-end testing:

```bash
cd web
npm install -D @playwright/test
npx playwright install
```

### Writing E2E Tests

```typescript
// web/e2e/trace-flow.spec.ts
import { test, expect } from '@playwright/test'

test('complete trace flow', async ({ page }) => {
  // Navigate to dashboard
  await page.goto('http://localhost:5173')

  // Wait for traces to load
  await expect(page.locator('.trace-list')).toBeVisible()

  // Click on a trace
  await page.click('.trace-item:first-child')

  // Wait for trace details to load
  await expect(page.locator('.trace-details')).toBeVisible()

  // Verify span is displayed
  await expect(page.locator('.span-item')).toBeVisible()

  // Click on a span
  await page.click('.span-item:first-child')

  // Verify span details
  await expect(page.locator('.span-details')).toBeVisible()
})

test('filter traces by service', async ({ page }) => {
  await page.goto('http://localhost:5173')

  // Enter filter
  await page.fill('.filter-input', 'user-service')
  await page.click('.filter-button')

  // Wait for filtered results
  await expect(page.locator('.trace-item')).toHaveCount(1)
})
```

### Running E2E Tests

```bash
cd web
npx playwright test

# Run with UI
npx playwright test --ui

# Run in headed mode
npx playwright test --headed
```

## Test Coverage

### Go Coverage

Generate coverage report:

```bash
go test ./... -coverprofile=coverage.out
go tool cover -html=coverage.out -o coverage.html
```

View coverage in browser:

```bash
open coverage.html
```

### Frontend Coverage

Generate coverage report:

```bash
cd web
npm run test:coverage
```

View coverage report:

```bash
open coverage/index.html
```

### Coverage Thresholds

Set minimum coverage thresholds:

```bash
# Go
go test ./... -coverprofile=coverage.out
go tool cover -func=coverage.out | grep total

# Frontend
cd web
npm run test:coverage
```

## Best Practices

### Go Testing

1. **Test Public API** — Test public functions and methods, not implementation details
2. **Use Table-Driven Tests** — For multiple test cases
3. **Keep Tests Independent** — Each test should run in isolation
4. **Use Test Doubles** — Mock or fake external dependencies
5. **Test Error Cases** — Test both success and error paths
6. **Keep Tests Fast** — Avoid slow tests in the unit test suite
7. **Use Subtests** — Organize related tests

### Frontend Testing

1. **Test User Behavior** — Test what users see and do, not implementation
2. **Use Testing Library** — Prefer @testing-library/react over enzyme
3. **Mock API Calls** — Mock external API calls
4. **Test Loading States** — Test loading, error, and success states
5. **Test Accessibility** — Ensure components are accessible
6. **Keep Tests Focused** — One assertion per test when possible
7. **Use Descriptive Names** — Test names should describe what they test

### General Testing

1. **Test Early and Often** — Write tests as you write code
2. **Keep Tests Maintainable** — Tests should be easy to understand and modify
3. **Use Continuous Integration** — Run tests on every commit
4. **Review Test Coverage** — Aim for high but not 100% coverage
5. **Test Edge Cases** — Test boundary conditions and error cases
6. **Document Tests** — Add comments for complex test logic

## CI/CD Integration

### GitHub Actions

Configure automated testing in GitHub Actions:

```yaml
# .github/workflows/test.yml
name: Test

on:
  push:
    branches: [ main, develop ]
  pull_request:
    branches: [ main, develop ]

jobs:
  test-backend:
    runs-on: ubuntu-latest
    steps:
    - uses: actions/checkout@v3
    - name: Set up Go
      uses: actions/setup-go@v4
      with:
        go-version: '1.25'
    - name: Run tests
      run: go test ./... -race -coverprofile=coverage.out
    - name: Upload coverage
      uses: codecov/codecov-action@v3
      with:
        files: ./coverage.out

  test-frontend:
    runs-on: ubuntu-latest
    steps:
    - uses: actions/checkout@v3
    - name: Set up Node.js
      uses: actions/setup-node@v3
      with:
        node-version: '22'
    - name: Install dependencies
      run: cd web && npm install
    - name: Run tests
      run: cd web && npm test
    - name: Run E2E tests
      run: cd web && npx playwright test
```

## Troubleshooting

### Flaky Tests

Flaky tests fail intermittently. To fix them:

1. **Remove Race Conditions** — Use proper synchronization
2. **Add Waits** — Use proper wait mechanisms
3. **Isolate Tests** — Ensure tests don't depend on each other
4. **Mock Time** — Use fake time for time-sensitive tests
5. **Seed Randomness** — Use consistent seeds for random data

### Slow Tests

To improve test performance:

1. **Run Tests in Parallel** — Use `-parallel` flag
2. **Use Test Caching** — Go caches test results
3. **Avoid Sleep** — Use proper synchronization
4. **Mock External Dependencies** — Don't call real APIs
5. **Use In-Memory Databases** — For database tests

### Test Failures in CI

When tests fail in CI but pass locally:

1. **Check Environment** — Ensure CI environment matches local
2. **Check Dependencies** — Verify all dependencies are installed
3. **Check Timeouts** — CI might be slower
4. **Check Resource Limits** — CI might have limited resources
5. **Check Parallel Execution** — Tests might interfere with each other

## Resources

- [Go Testing](https://golang.org/pkg/testing/)
- [Testify](https://github.com/stretchr/testify)
- [Vitest](https://vitest.dev/)
- [Testing Library](https://testing-library.com/)
- [Playwright](https://playwright.dev/)
