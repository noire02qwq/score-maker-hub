// 统一 API 客户端：兼容 Docker 同源反代与下期 Wails 桌面地址注入

function resolveApiBase(): string {
  const w = window as unknown as {
    go?: { main?: { App?: { GetApiBase?: () => unknown } } }
  }
  try {
    const fn = w.go?.main?.App?.GetApiBase
    if (typeof fn === 'function') {
      const v = fn()
      if (typeof v === 'string' && v) return v.replace(/\/$/, '')
    }
  } catch {
    // Wails 运行时未注入时退回同源 /api
  }
  return (import.meta.env.VITE_API_BASE ?? '').replace(/\/$/, '')
}

export function apiUrl(path: string): string {
  return `${resolveApiBase()}${path}`
}

async function getJson<T>(path: string): Promise<T> {
  const resp = await fetch(apiUrl(path))
  if (!resp.ok) {
    throw new Error(`${resp.status} ${resp.statusText}`)
  }
  return (await resp.json()) as T
}

export interface RuntimeHealth {
  url: string
  reachable: boolean
  status: string
  role?: string
  error?: string
}

export interface HealthResponse {
  status: string
  storage: {
    mode: string
    ok: boolean
    error?: string
  }
  runtimes: {
    band: RuntimeHealth
    piano: RuntimeHealth
  }
}

export interface ModelSpec {
  id: string
  display_name: string
  category: 'piano' | 'band'
  runtime: 'band' | 'piano'
  description: string
  repo_url: string
  license: string
  weights_license: string
  accepted_exts: string[]
  requires_hf_token: boolean
  requires_cuda: boolean
  outputs: string[]
  available: boolean
  disabled_reason?: string
  disabled_action?: string
}

export interface CudaInfo {
  available: boolean
  reason?: string
  host?: {
    available: boolean
    name?: string
    driver?: string
    cuda?: string
    memory_mib?: number
    reason?: string
  }
  torch?: {
    available: boolean
    version?: string
    build?: string
    reason?: string
  }
}

export interface CapabilitiesResponse {
  cuda: CudaInfo
  hf_token_configured: boolean
  default_output_dir: string
  host_output_root: string
  host_models_root: string
  models: ModelSpec[]
}

export interface WeightStatus {
  id: string
  model_id: string
  display_name: string
  sub_dir: string
  estimated_mb: number
  requires_hf_token: boolean
  requires_cuda: boolean
  license: string
  official_url: string
  mirror_url: string
  gate_page_url?: string
  local_path: string
  status: 'ready' | 'missing' | 'builtin'
  present_files: number
  total_bytes: number
}

export interface WeightsResponse {
  models_dir: string
  hf_token_configured: boolean
  weights: WeightStatus[]
}

export const fetchHealth = () => getJson<HealthResponse>('/api/v1/health')
export const fetchCapabilities = () => getJson<CapabilitiesResponse>('/api/v1/system/capabilities')
export const fetchModelWeights = () => getJson<WeightsResponse>('/api/v1/models/weights')
