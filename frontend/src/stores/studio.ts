import { defineStore } from 'pinia'
import { computed, ref } from 'vue'
import {
  fetchMuScriptorInstruments,
  fetchTaskById,
  startTaskApi,
  stopTaskApi,
  subscribeTaskEvents,
  updateTask,
  uploadTaskDraft,
  type BeatGrid,
  type InstrumentGroup,
  type Task,
  type TaskEvent,
  type TaskLiveNote,
} from '../api/client'

export const useStudioStore = defineStore('studio', () => {
  const currentTask = ref<Task | null>(null)
  const taskLoading = ref(false)
  const modelId = ref<string>('duet')
  const outputParentDir = ref<string>('')
  const modelConfig = ref<Record<string, unknown>>({})
  const instrumentGroups = ref<InstrumentGroup[]>([])

  const liveProgress = ref(0)
  const liveStage = ref('')
  const liveError = ref('')
  const beatGrid = ref<BeatGrid | null>(null)
  const noteMap = ref<Map<number, TaskLiveNote>>(new Map())

  let unsubSSE: (() => void) | null = null
  let loadSeq = 0

  const liveNotes = computed(() => Array.from(noteMap.value.values()))
  const isRunning = computed(() => currentTask.value?.status === 'running')
  const isQueued = computed(() => currentTask.value?.status === 'queued')
  const isBusy = computed(() => isRunning.value || isQueued.value)

  function clearLive() {
    liveProgress.value = 0
    liveStage.value = ''
    liveError.value = ''
    beatGrid.value = null
    noteMap.value = new Map()
  }

  function disconnectSSE() {
    unsubSSE?.()
    unsubSSE = null
  }

  function applyEvent(ev: TaskEvent) {
    if (currentTask.value && ev.task_id && ev.task_id !== currentTask.value.id) {
      return
    }
    if (ev.type === 'beat_grid' && ev.beat_grid) {
      beatGrid.value = ev.beat_grid
      return
    }
    if (ev.type === 'progress') {
      liveProgress.value = ev.progress ?? liveProgress.value
      liveStage.value = ev.stage ?? liveStage.value
      if (currentTask.value) {
        currentTask.value.progress = liveProgress.value
        currentTask.value.stage_text = liveStage.value
      }
      return
    }
    if (ev.type === 'note_start' && ev.index !== undefined && ev.pitch !== undefined && ev.start_time !== undefined) {
      const next = new Map(noteMap.value)
      next.set(ev.index, {
        index: ev.index,
        instrument: ev.instrument || 'unknown',
        pitch: ev.pitch,
        start: ev.start_time,
        end: ev.start_time + 0.15,
      })
      noteMap.value = next
      return
    }
    if (ev.type === 'note_end' && ev.start_event_index !== undefined && ev.end_time !== undefined) {
      const existing = noteMap.value.get(ev.start_event_index)
      if (existing) {
        const next = new Map(noteMap.value)
        next.set(ev.start_event_index, { ...existing, end: ev.end_time })
        noteMap.value = next
      }
      return
    }
    if (ev.type === 'status' && ev.status) {
      if (currentTask.value) {
        currentTask.value.status = ev.status
        if (ev.stage) currentTask.value.stage_text = ev.stage
        if (ev.progress !== undefined) currentTask.value.progress = ev.progress
      }
      if (ev.progress !== undefined) liveProgress.value = ev.progress
      if (ev.stage) liveStage.value = ev.stage
      return
    }
    if (ev.type === 'complete') {
      liveProgress.value = 100
      liveStage.value = ev.stage || '已完成'
      if (currentTask.value) {
        currentTask.value.status = 'completed'
        currentTask.value.progress = 100
        currentTask.value.stage_text = liveStage.value
      }
      disconnectSSE()
      return
    }
    if (ev.type === 'error') {
      liveError.value = ev.error || '执行失败'
      liveStage.value = ev.stage || '运行失败'
      if (currentTask.value) {
        currentTask.value.status = 'failed'
        currentTask.value.error_message = liveError.value
      }
      disconnectSSE()
    }
  }

  function connectSSE(taskId: string) {
    disconnectSSE()
    if (typeof EventSource === 'undefined') return
    unsubSSE = subscribeTaskEvents(taskId, applyEvent)
  }

  async function loadInstruments() {
    if (instrumentGroups.value.length > 0) return
    try {
      const resp = await fetchMuScriptorInstruments()
      instrumentGroups.value = resp.groups ?? []
    } catch {
      instrumentGroups.value = []
    }
  }

  async function uploadAndCreateDraft(file: File, nextModelId: string, parentDir: string) {
    loadSeq += 1
    taskLoading.value = false
    disconnectSSE()
    const task = await uploadTaskDraft(file, nextModelId, parentDir)
    currentTask.value = task
    modelId.value = task.model_id
    outputParentDir.value = task.output_parent_dir || ''
    modelConfig.value = { ...(task.model_config ?? {}) }
    clearLive()
    return task
  }

  async function loadTask(id: string) {
    const seq = ++loadSeq
    taskLoading.value = true
    disconnectSSE()
    if (currentTask.value && currentTask.value.id !== id) {
      currentTask.value = null
      clearLive()
    }
    try {
      const task = await fetchTaskById(id)
      if (seq !== loadSeq) return task
      currentTask.value = task
      modelId.value = task.model_id
      outputParentDir.value = task.output_parent_dir || ''
      modelConfig.value = { ...(task.model_config ?? {}) }
      clearLive()
      liveProgress.value = task.progress
      liveStage.value = task.stage_text
      liveError.value = task.status === 'failed' ? task.error_message || '' : ''
      if (task.status === 'running' || task.status === 'queued') {
        connectSSE(task.id)
      }
      return task
    } finally {
      if (seq === loadSeq) {
        taskLoading.value = false
      }
    }
  }

  async function saveDraftConfig() {
    if (!currentTask.value) return null
    const updated = await updateTask(currentTask.value.id, {
      model_id: modelId.value,
      output_parent_dir: outputParentDir.value,
      model_config: modelConfig.value,
    })
    currentTask.value = updated
    return updated
  }

  async function startRun() {
    if (!currentTask.value) throw new Error('请先在「配置」页上传音频并创建任务')
    await saveDraftConfig()
    clearLive()
    const started = await startTaskApi(currentTask.value.id)
    currentTask.value = started
    liveProgress.value = started.progress
    liveStage.value = started.stage_text
    connectSSE(started.id)
    return started
  }

  async function stopRun() {
    if (!currentTask.value) return
    await stopTaskApi(currentTask.value.id)
    disconnectSSE()
    const refreshed = await fetchTaskById(currentTask.value.id)
    currentTask.value = refreshed
    liveProgress.value = refreshed.progress
    liveStage.value = refreshed.stage_text
  }

  function resetDraft(defaultModel = 'duet') {
    loadSeq += 1
    taskLoading.value = false
    disconnectSSE()
    currentTask.value = null
    modelId.value = defaultModel
    outputParentDir.value = ''
    modelConfig.value = {}
    clearLive()
  }

  return {
    currentTask,
    taskLoading,
    modelId,
    outputParentDir,
    modelConfig,
    instrumentGroups,
    liveProgress,
    liveStage,
    liveError,
    beatGrid,
    liveNotes,
    isRunning,
    isQueued,
    isBusy,
    clearLive,
    applyEvent,
    connectSSE,
    disconnectSSE,
    loadInstruments,
    uploadAndCreateDraft,
    loadTask,
    saveDraftConfig,
    startRun,
    stopRun,
    resetDraft,
  }
})
