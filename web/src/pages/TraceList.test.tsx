import { describe, it, expect } from 'vitest'

describe('TraceList', () => {
  it('can be imported', async () => {
    const module = await import('./TraceList')
    expect(module.default).toBeDefined()
  })
})
