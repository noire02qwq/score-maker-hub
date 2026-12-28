import { beforeEach, describe, expect, it, vi } from 'vitest'
import { apiUrl, initApiBase, resetApiBaseCacheForTest } from './client'

describe('api client base resolution', () => {
  beforeEach(() => {
    resetApiBaseCacheForTest()
    delete (window as unknown as { go?: unknown }).go
  })

  it('uses relative path when Wails runtime is absent', async () => {
    const base = await initApiBase()
    expect(base).toBe('')
    expect(apiUrl('/api/v1/health')).toBe('/api/v1/health')
  })

  it('awaits async Promise<string> from Wails GetApiBase()', async () => {
    const getApiBase = vi.fn().mockResolvedValue('http://127.0.0.1:54321/')
    ;(window as unknown as { go?: unknown }).go = {
      main: { App: { GetApiBase: getApiBase } },
    }

    const base = await initApiBase()
    expect(base).toBe('http://127.0.0.1:54321')
    expect(getApiBase).toHaveBeenCalledTimes(1)
    expect(apiUrl('/api/v1/models/weights')).toBe('http://127.0.0.1:54321/api/v1/models/weights')
  })
})
