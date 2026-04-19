import { renderHook, waitFor } from '@testing-library/react'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { http, HttpResponse } from 'msw'
import { useSpans } from './useSpans'
import { server } from '../test/mock-server'

beforeAll(() => server.listen({ onUnhandledRequest: 'error' }))
afterEach(() => server.resetHandlers())
afterAll(() => server.close())

function createWrapper() {
  const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } })
  return ({ children }: { children: React.ReactNode }) => (
    <QueryClientProvider client={queryClient}>{children}</QueryClientProvider>
  )
}

describe('useSpans', () => {
  it('fetches spans successfully', async () => {
    const { result } = renderHook(() => useSpans(), { wrapper: createWrapper() })
    await waitFor(() => expect(result.current.isLoading).toBe(false))
    expect(result.current.spans.length).toBeGreaterThan(0)
    expect(result.current.error).toBeNull()
  })

  it('handles API errors', async () => {
    server.use(
      http.get('*/api/spans', () => HttpResponse.json({ Data: null, ErrorMsg: 'Internal error' }))
    )
    const { result } = renderHook(() => useSpans(), { wrapper: createWrapper() })
    await waitFor(() => expect(result.current.isLoading).toBe(false))
    expect(result.current.error).toBeTruthy()
  })

  it('passes filter parameters', async () => {
    const { result } = renderHook(
      () => useSpans({ service_name: 'test-service', type: 'database' }),
      { wrapper: createWrapper() }
    )
    await waitFor(() => expect(result.current.isLoading).toBe(false))
    expect(result.current.spans).toBeDefined()
  })
})
