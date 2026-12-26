import { createPinia, setActivePinia } from 'pinia'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { useSettingsStore } from './settings'
import { useThemeStore } from './theme'

function mockJsonResponse(data: unknown, status = 200) {
  return new Response(JSON.stringify(data), {
    status,
    headers: { 'Content-Type': 'application/json' },
  })
}

describe('settings store', () => {
  beforeEach(() => {
    localStorage.clear()
    setActivePinia(createPinia())
    vi.restoreAllMocks()
  })

  it('loads settings, capabilities, and weights and syncs theme store', async () => {
    const fetchMock = vi.spyOn(globalThis, 'fetch').mockImplementation(async (input) => {
      const url = String(input)
      if (url.endsWith('/api/v1/settings')) {
        return mockJsonResponse({
          theme: 'yamaha-montage',
          hf_token_configured: false,
          hf_token_masked: '',
          hf_endpoint: 'https://hf-mirror.com',
          default_output_dir: '/data/outputs',
          output_dir_writable: true,
          host_output_root: './data/outputs',
          host_models_root: './data/models',
        })
      }
      if (url.endsWith('/api/v1/system/capabilities')) {
        return mockJsonResponse({
          cuda: { available: false, reason: 'no runtime' },
          download_links: { nvidia_driver: 'https://nvidia.example/driver' },
          hf_token_configured: false,
          default_output_dir: '/data/outputs',
          host_output_root: './data/outputs',
          host_models_root: './data/models',
          models: [{ id: 'muscriptor', available: false, disabled_action: 'settings_hf' }],
        })
      }
      if (url.endsWith('/api/v1/models/weights')) {
        return mockJsonResponse({
          models_dir: '/data/models',
          hf_token_configured: false,
          weights: [
            { id: 'duet', status: 'ready', estimated_mb: 450, total_bytes: 1000 },
            { id: 'muscriptor-small', status: 'missing', estimated_mb: 400, total_bytes: 0 },
          ],
        })
      }
      return mockJsonResponse({}, 404)
    })

    const store = useSettingsStore()
    const theme = useThemeStore()
    await store.loadAll()

    expect(fetchMock).toHaveBeenCalledTimes(3)
    expect(theme.mode).toBe('yamaha-montage')
    expect(store.hfTokenConfigured).toBe(false)
    expect(store.readyWeightsCount).toBe(1)
  })

  it('saves HF token and refreshes capabilities', async () => {
    let tokenSaved = false
    vi.spyOn(globalThis, 'fetch').mockImplementation(async (input, init) => {
      const url = String(input)
      if (url.endsWith('/api/v1/settings') && init?.method === 'PUT') {
        const body = JSON.parse(String(init.body))
        if (body.hf_token === 'hf_abc123456') tokenSaved = true
        if (body.clear_hf_token) tokenSaved = false
        return mockJsonResponse({
          theme: 'nord-stage',
          hf_token_configured: tokenSaved,
          hf_token_masked: tokenSaved ? 'hf_a...3456' : '',
          hf_endpoint: 'https://hf-mirror.com',
          default_output_dir: '/data/outputs',
          output_dir_writable: true,
          host_output_root: './data/outputs',
          host_models_root: './data/models',
        })
      }
      if (url.endsWith('/api/v1/system/capabilities')) {
        return mockJsonResponse({
          cuda: { available: false },
          hf_token_configured: tokenSaved,
          default_output_dir: '/data/outputs',
          host_output_root: './data/outputs',
          host_models_root: './data/models',
          models: [{ id: 'muscriptor', available: tokenSaved }],
        })
      }
      return mockJsonResponse({ models_dir: '/data/models', hf_token_configured: tokenSaved, weights: [] })
    })

    const store = useSettingsStore()
    await store.saveSettings({ hf_token: 'hf_abc123456' })
    expect(store.hfTokenConfigured).toBe(true)
    expect(store.settings?.hf_token_masked).toBe('hf_a...3456')
    expect(store.models[0]?.available).toBe(true)

    await store.clearHfToken()
    expect(store.hfTokenConfigured).toBe(false)
    expect(store.models[0]?.available).toBe(false)
  })

  it('probes CUDA and invokes weight download/cancel endpoints', async () => {
    const called: string[] = []
    vi.spyOn(globalThis, 'fetch').mockImplementation(async (input, init) => {
      const url = String(input)
      called.push(`${init?.method ?? 'GET'} ${url}`)
      if (url.endsWith('/api/v1/system/cuda/probe')) {
        return mockJsonResponse({
          available: true,
          reason: '',
          host: { available: true, name: 'RTX 4070' },
          torch: { available: true, version: '12.8' },
          download_links: {},
        })
      }
      if (url.includes('/models/weights/duet/download')) {
        return mockJsonResponse({ id: 'duet', started: true }, 202)
      }
      if (url.includes('/models/weights/duet/cancel')) {
        return mockJsonResponse({ id: 'duet', cancelled: true })
      }
      return mockJsonResponse({ models_dir: '/data/models', hf_token_configured: false, weights: [] })
    })

    const store = useSettingsStore()
    await store.probeCuda()
    expect(store.cudaAvailable).toBe(true)
    expect(store.cuda?.host?.name).toBe('RTX 4070')

    await store.downloadWeight('duet', 'hf-mirror')
    await store.cancelWeight('duet')
    expect(called.some((c) => c.includes('POST /api/v1/system/cuda/probe'))).toBe(true)
    expect(called.some((c) => c.includes('POST /api/v1/models/weights/duet/download'))).toBe(true)
    expect(called.some((c) => c.includes('POST /api/v1/models/weights/duet/cancel'))).toBe(true)
  })
})
