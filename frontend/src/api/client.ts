// 统一 API 客户端：兼容 Docker 同源反代与 Wails 桌面地址注入

let cachedApiBase = ''

export function resetApiBaseCacheForTest(): void {
  cachedApiBase = ''
}

export async function initApiBase(): Promise<string> {
  const w = window as unknown as {
    go?: { main?: { App?: { GetApiBase?: () => Promise<string> | string } } }
  }
  const fn = w.go?.main?.App?.GetApiBase
  if (typeof fn !== 'function') {
    return ''
  }
  for (let attempt = 0; attempt < 15; attempt++) {
    try {
      const val = await fn()
      if (typeof val === 'string' && val.trim()) {
        cachedApiBase = val.trim().replace(/\/$/, '')
        return cachedApiBase
      }
    } catch {
      // ignore transient startup errors and retry
    }
    if (attempt < 14) {
      await new Promise((resolve) => setTimeout(resolve, 100))
    }
  }
  return ''
}

function resolveApiBase(): string {
  if (cachedApiBase) {
    return cachedApiBase
  }
  return (import.meta.env.VITE_API_BASE ?? '').replace(/\/$/, '')
}

export function apiUrl(path: string): string {
  return `${resolveApiBase()}${path}`
}

export function isWailsDesktop(): boolean {
  const w = window as unknown as {
    go?: { main?: { App?: { SelectDirectory?: (dir?: string) => Promise<string> } } }
  }
  return typeof w.go?.main?.App?.SelectDirectory === 'function'
}

export async function selectNativeDirectory(defaultPath?: string): Promise<string | null> {
  const w = window as unknown as {
    go?: { main?: { App?: { SelectDirectory?: (dir?: string) => Promise<string> } } }
  }
  const fn = w.go?.main?.App?.SelectDirectory
  if (typeof fn !== 'function') return null
  try {
    const picked = await fn(defaultPath)
    return typeof picked === 'string' && picked.trim() ? picked.trim() : null
  } catch {
    return null
  }
}

export interface DesktopInfo {
  version: string
  os: string
  arch: string
  install_dir: string
  data_root: string
  data_dir: string
  models_dir: string
  outputs_dir: string
  sqlite_path: string
  api_base: string
  setup_exe: string
  setup_found: boolean
}

export interface DiagnosticItem {
  id: string
  label: string
  status: 'ok' | 'missing' | 'optional'
  detail: string
  path?: string
  required: boolean
}

export interface DiagnosticsReport {
  os: string
  arch: string
  install_dir: string
  data_root: string
  nvidia_present: boolean
  items: DiagnosticItem[]
  all_required_ok: boolean
  checked_at: string
}

export interface RepairResult {
  ok: boolean
  output: string
  error?: string
}

interface WailsDesktopBridge {
  OpenInFileManager?: (path: string) => Promise<void>
  GetDesktopInfo?: () => Promise<DesktopInfo>
  RunDiagnostics?: () => Promise<DiagnosticsReport>
  RunRepair?: (torchBackend: string, mirror: string) => Promise<RepairResult>
}

function getWailsBridge(): WailsDesktopBridge | null {
  const w = window as unknown as { go?: { main?: { App?: WailsDesktopBridge } } }
  return w.go?.main?.App ?? null
}

export async function openInFileManager(path: string): Promise<boolean> {
  const fn = getWailsBridge()?.OpenInFileManager
  if (typeof fn !== 'function') return false
  await fn(path)
  return true
}

export async function getDesktopInfo(): Promise<DesktopInfo | null> {
  const fn = getWailsBridge()?.GetDesktopInfo
  if (typeof fn !== 'function') return null
  return fn()
}

export async function runDesktopDiagnostics(): Promise<DiagnosticsReport | null> {
  const fn = getWailsBridge()?.RunDiagnostics
  if (typeof fn !== 'function') return null
  return fn()
}

export async function runDesktopRepair(torchBackend: string, mirror: string): Promise<RepairResult | null> {
  const fn = getWailsBridge()?.RunRepair
  if (typeof fn !== 'function') return null
  return fn(torchBackend, mirror)
}

export interface DirEntry {
  name: string
  path: string
}

export interface ListDirsResponse {
  root: string
  host_root: string
  current: string
  parent: string
  entries: DirEntry[]
}

export async function listDirs(path?: string): Promise<ListDirsResponse> {
  const q = path ? `?path=${encodeURIComponent(path)}` : ''
  return requestJson<ListDirsResponse>(`/api/v1/fs/dirs${q}`)
}

export async function createDir(parent: string, name: string): Promise<DirEntry> {
  return requestJson<DirEntry>('/api/v1/fs/mkdir', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ parent, name }),
  })
}

async function requestJson<T>(path: string, init?: RequestInit): Promise<T> {
  const resp = await fetch(apiUrl(path), init)
  if (!resp.ok) {
    let msg = `${resp.status} ${resp.statusText}`
    try {
      const body = (await resp.json()) as { error?: string }
      if (body?.error) msg = body.error
    } catch {
      // ignore non-JSON body
    }
    throw new Error(msg)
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
  description_key?: string
  repo_url: string
  license: string
  weights_license: string
  accepted_exts: string[]
  requires_hf_token: boolean
  requires_cuda: boolean
  musicxml_mode?: 'native' | 'adapted'
  musicxml_label?: string
  musicxml_label_key?: string
  outputs: string[]
  available: boolean
  disabled_reason?: string
  disabled_reason_key?: string
  disabled_action?: string
}

export interface CudaSide {
  available: boolean
  name?: string
  driver?: string
  cuda?: string
  version?: string
  build?: string
  memory_mib?: number
  reason?: string
}

export interface CudaInfo {
  available: boolean
  reason?: string
  host?: CudaSide
  torch?: CudaSide
}

export interface CudaProbeResponse extends CudaInfo {
  download_links?: Record<string, string>
}

export interface CapabilitiesResponse {
  cuda: CudaInfo
  download_links?: Record<string, string>
  hf_token_configured: boolean
  default_output_dir: string
  host_output_root: string
  host_models_root: string
  models: ModelSpec[]
}

export interface SettingsResponse {
  theme: string
  locale?: string
  hf_token_configured: boolean
  hf_token_masked: string
  hf_endpoint: string
  default_output_dir: string
  output_dir_writable: boolean
  host_output_root: string
  host_models_root: string
}

export interface UpdateSettingsPayload {
  theme?: string
  locale?: string
  hf_token?: string
  clear_hf_token?: boolean
  hf_endpoint?: string
  default_output_dir?: string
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
  status: 'ready' | 'missing' | 'builtin' | 'downloading' | 'error'
  present_files: number
  total_bytes: number
  downloaded_bytes?: number
  expected_bytes?: number
  percent?: number
  active_file?: string
  download_error?: string
}

export interface WeightsResponse {
  models_dir: string
  hf_token_configured: boolean
  weights: WeightStatus[]
}

export const fetchHealth = () => requestJson<HealthResponse>('/api/v1/health')
export const fetchCapabilities = () => requestJson<CapabilitiesResponse>('/api/v1/system/capabilities')
export const probeCudaApi = () =>
  requestJson<CudaProbeResponse>('/api/v1/system/cuda/probe', { method: 'POST' })
export const fetchSettings = () => requestJson<SettingsResponse>('/api/v1/settings')
export const updateSettings = (payload: UpdateSettingsPayload) =>
  requestJson<SettingsResponse>('/api/v1/settings', {
    method: 'PUT',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(payload),
  })
export const fetchModelWeights = () => requestJson<WeightsResponse>('/api/v1/models/weights')
export const startWeightDownload = (id: string, source: 'hf-mirror' | 'hf') =>
  requestJson<{ id: string; started: boolean; source: string }>(`/api/v1/models/weights/${id}/download`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ source }),
  })
export const cancelWeightDownload = (id: string) =>
  requestJson<{ id: string; cancelled: boolean }>(`/api/v1/models/weights/${id}/cancel`, {
    method: 'POST',
  })
export const startDownloadAllWeights = (source: 'hf-mirror' | 'hf') =>
  requestJson<{ source: string; started: string[]; skipped: Array<{ id: string; reason: string }> }>(
    '/api/v1/models/weights/download-all',
    {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ source }),
    },
  )

export type TaskStatus = 'draft' | 'queued' | 'running' | 'completed' | 'failed'
export type TaskTab = 'all' | 'draft' | 'queue' | 'completed'

export interface Task {
  id: string
  name: string
  model_id: string
  status: TaskStatus
  queue_order?: number
  input_filename: string
  input_path: string
  output_parent_dir: string
  output_dir: string
  model_config?: Record<string, unknown>
  progress: number
  stage_text: string
  error_message?: string
  duration_ms?: number
  created_at: string
  updated_at: string
  started_at?: string
  finished_at?: string
}

export interface DashboardCounts {
  all: number
  draft: number
  queue: number
  completed: number
}

export interface DashboardResponse {
  counts: DashboardCounts
  recent: {
    draft: Task[]
    queue: Task[]
    completed: Task[]
  }
  running: Task | null
}

export interface TasksListResponse {
  tab: TaskTab
  counts: DashboardCounts
  tasks: Task[]
}

export const fetchDashboard = () => requestJson<DashboardResponse>('/api/v1/dashboard')
export const fetchTasks = (tab: TaskTab) =>
  requestJson<TasksListResponse>(`/api/v1/tasks?tab=${tab}`)
export const createTaskDraft = (payload: {
  name: string
  model_id: string
  output_parent_dir?: string
  input_filename?: string
  model_config?: Record<string, unknown>
}) =>
  requestJson<Task>('/api/v1/tasks', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(payload),
  })
export const updateTask = (
  id: string,
  payload: {
    name?: string
    model_id?: string
    output_parent_dir?: string
    model_config?: Record<string, unknown>
  },
) =>
  requestJson<Task>(`/api/v1/tasks/${id}`, {
    method: 'PUT',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(payload),
  })
export const startTaskApi = (id: string) =>
  requestJson<Task>(`/api/v1/tasks/${id}/start`, { method: 'POST' })
export const stopTaskApi = (id: string) =>
  requestJson<{ id: string; stopped: boolean }>(`/api/v1/tasks/${id}/stop`, { method: 'POST' })
export const reorderQueueApi = (taskIds: string[]) =>
  requestJson<{ tasks: Task[] }>('/api/v1/queue/reorder', {
    method: 'PUT',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ task_ids: taskIds }),
  })
export const deleteTaskApi = (id: string, deleteFiles: boolean) =>
  requestJson<{ id: string; deleted: boolean; deleted_files: boolean }>(
    `/api/v1/tasks/${id}?delete_files=${deleteFiles ? 'true' : 'false'}`,
    { method: 'DELETE' },
  )

export interface InstrumentItem {
  id: string
  label: string
}

export interface InstrumentGroup {
  name: string
  items: InstrumentItem[]
}

export interface BeatGrid {
  bpm?: number
  beats_per_bar?: number
  steady?: boolean
}

export interface TaskLiveNote {
  index: number
  instrument: string
  pitch: number
  start: number
  end: number
}

export interface TaskEvent {
  type: 'status' | 'progress' | 'note_start' | 'note_end' | 'beat_grid' | 'complete' | 'error'
  task_id: string
  status?: TaskStatus
  progress?: number
  stage?: string
  index?: number
  pitch?: number
  start_time?: number
  end_time?: number
  start_event_index?: number
  instrument?: string
  beat_grid?: BeatGrid
  error?: string
  timestamp: string
}

export const fetchTaskById = (id: string) => requestJson<Task>(`/api/v1/tasks/${id}`)

export const fetchMuScriptorInstruments = () =>
  requestJson<{ groups: InstrumentGroup[] }>('/api/v1/models/muscriptor/instruments')

export const uploadTaskDraft = (file: File, modelId: string, outputParentDir: string, name?: string) => {
  const form = new FormData()
  form.append('file', file)
  form.append('model_id', modelId)
  if (outputParentDir.trim()) form.append('output_parent_dir', outputParentDir.trim())
  if (name?.trim()) form.append('name', name.trim())
  return requestJson<Task>('/api/v1/tasks', {
    method: 'POST',
    body: form,
  })
}

export function subscribeTaskEvents(
  taskId: string,
  onEvent: (ev: TaskEvent) => void,
  onError?: () => void,
): () => void {
  const es = new EventSource(apiUrl(`/api/v1/tasks/${taskId}/events`))
  es.onmessage = (msg) => {
    try {
      onEvent(JSON.parse(msg.data) as TaskEvent)
    } catch {
      // ignore malformed frame
    }
  }
  es.onerror = () => {
    onError?.()
  }
  return () => es.close()
}

export type ArtifactKind = 'dir' | 'midi' | 'pdf' | 'musicxml' | 'audio' | 'json' | 'csv' | 'text' | 'binary'

export interface ArtifactNode {
  name: string
  path: string
  is_dir: boolean
  size: number
  kind: ArtifactKind
  children?: ArtifactNode[]
}

export interface ArtifactTreeResponse {
  task_id: string
  output_dir: string
  file_count: number
  total_bytes: number
  tree: ArtifactNode[]
}

export const fetchArtifactTree = (taskId: string) =>
  requestJson<ArtifactTreeResponse>(`/api/v1/tasks/${taskId}/artifacts/tree`)

export const artifactFileUrl = (taskId: string, relPath: string, download = false) => {
  const qs = new URLSearchParams({ path: relPath })
  if (download) qs.set('download', '1')
  return apiUrl(`/api/v1/tasks/${taskId}/artifacts/file?${qs.toString()}`)
}

export const artifactZipUrl = (taskId: string) =>
  apiUrl(`/api/v1/tasks/${taskId}/artifacts/zip`)
