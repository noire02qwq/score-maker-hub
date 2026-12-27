import { createPinia, setActivePinia } from 'pinia'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { useStudioStore } from './studio'

function jsonResp(data: unknown, status = 200) {
  return new Response(JSON.stringify(data), {
    status,
    headers: { 'Content-Type': 'application/json' },
  })
}

describe('studio store', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
    vi.restoreAllMocks()
  })

  it('tracks live note_start, note_end, progress, and beat_grid SSE events', () => {
    const store = useStudioStore()
    store.applyEvent({ type: 'beat_grid', task_id: 't1', beat_grid: { bpm: 120, beats_per_bar: 4 }, timestamp: '' })
    store.applyEvent({ type: 'progress', task_id: 't1', status: 'running', progress: 45, stage: '推理中', timestamp: '' })
    store.applyEvent({
      type: 'note_start',
      task_id: 't1',
      index: 7,
      pitch: 64,
      start_time: 1.2,
      instrument: 'acoustic_grand_piano',
      timestamp: '',
    })
    store.applyEvent({
      type: 'note_end',
      task_id: 't1',
      start_event_index: 7,
      end_time: 2.0,
      timestamp: '',
    })

    expect(store.beatGrid?.bpm).toBe(120)
    expect(store.liveProgress).toBe(45)
    expect(store.liveStage).toBe('推理中')
    expect(store.liveNotes).toHaveLength(1)
    expect(store.liveNotes[0]).toMatchObject({
      index: 7,
      pitch: 64,
      start: 1.2,
      end: 2.0,
      instrument: 'acoustic_grand_piano',
    })
  })

  it('uploads audio and creates draft with auto-stripped task name', async () => {
    vi.spyOn(globalThis, 'fetch').mockImplementation(async (input, init) => {
      if (String(input).endsWith('/api/v1/tasks') && init?.method === 'POST') {
        expect(init.body).toBeInstanceOf(FormData)
        return jsonResp({
          id: 't-upload',
          name: '夜曲Op9No2',
          model_id: 'duet',
          status: 'draft',
          input_filename: '夜曲Op9No2.mp3',
          input_path: '/data/uploads/t-upload/夜曲Op9No2.mp3',
          output_parent_dir: '/data/outputs',
          output_dir: '/data/outputs/夜曲Op9No2',
          model_config: { auto_keys: true },
          progress: 0,
          stage_text: '配置中',
          created_at: '',
          updated_at: '',
        }, 201)
      }
      return jsonResp({}, 404)
    })

    const store = useStudioStore()
    const file = new File(['abc'], '夜曲Op9No2.mp3', { type: 'audio/mpeg' })
    const task = await store.uploadAndCreateDraft(file, 'duet', '')
    expect(task.name).toBe('夜曲Op9No2')
    expect(store.currentTask?.id).toBe('t-upload')
    expect(store.modelId).toBe('duet')
  })

  it('resets status to draft when stop event arrives', () => {
    const store = useStudioStore()
    store.currentTask = {
      id: 't1',
      name: 'Demo',
      model_id: 'muscriptor',
      status: 'running',
      input_filename: 'Demo.wav',
      input_path: '',
      output_parent_dir: '',
      output_dir: '',
      progress: 50,
      stage_text: '推理中',
      created_at: '',
      updated_at: '',
    }
    store.applyEvent({ type: 'status', task_id: 't1', status: 'draft', progress: 0, stage: '已停止', timestamp: '' })
    expect(store.currentTask?.status).toBe('draft')
    expect(store.liveProgress).toBe(0)
  })

  it('ignores SSE events from a different task and detaches cleanly via resetDraft', () => {
    const store = useStudioStore()
    store.currentTask = {
      id: 't-active',
      name: 'Active',
      model_id: 'duet',
      status: 'running',
      input_filename: 'Active.wav',
      input_path: '',
      output_parent_dir: '',
      output_dir: '',
      progress: 40,
      stage_text: '运行中',
      created_at: '',
      updated_at: '',
    }
    store.liveProgress = 40
    store.applyEvent({ type: 'progress', task_id: 't-other', status: 'running', progress: 99, stage: 'stale', timestamp: '' })
    expect(store.liveProgress).toBe(40)
    expect(store.currentTask?.progress).toBe(40)

    store.resetDraft('bytedance')
    expect(store.currentTask).toBeNull()
    expect(store.modelId).toBe('bytedance')
    expect(store.liveProgress).toBe(0)
    expect(store.isBusy).toBe(false)
  })

  it('clears stale task immediately on loadTask and resolves race conditions safely', async () => {
    const resolvers: Record<string, (resp: Response) => void> = {}
    vi.spyOn(globalThis, 'fetch').mockImplementation((input) => {
      const url = String(input)
      const id = url.split('/').pop() || ''
      return new Promise<Response>((resolve) => {
        resolvers[id] = resolve
      })
    })

    const store = useStudioStore()
    store.currentTask = {
      id: 't-old',
      name: 'Old Task',
      model_id: 'duet',
      status: 'completed',
      input_filename: 'old.wav',
      input_path: '',
      output_parent_dir: '',
      output_dir: '',
      progress: 100,
      stage_text: '已完成',
      created_at: '',
      updated_at: '',
    }

    const p1 = store.loadTask('t-1')
    expect(store.taskLoading).toBe(true)
    expect(store.currentTask).toBeNull()

    const p2 = store.loadTask('t-2')
    expect(store.taskLoading).toBe(true)

    resolvers['t-2'](
      jsonResp({
        id: 't-2',
        name: 'Task Two',
        model_id: 'transkun',
        status: 'running',
        input_filename: 'two.wav',
        input_path: '',
        output_parent_dir: '',
        output_dir: '',
        progress: 60,
        stage_text: '运行中',
        created_at: '',
        updated_at: '',
      }),
    )
    await p2
    expect(store.currentTask?.id).toBe('t-2')
    expect(store.taskLoading).toBe(false)

    resolvers['t-1'](
      jsonResp({
        id: 't-1',
        name: 'Task One (Stale)',
        model_id: 'bytedance',
        status: 'completed',
        input_filename: 'one.wav',
        input_path: '',
        output_parent_dir: '',
        output_dir: '',
        progress: 100,
        stage_text: '已完成',
        created_at: '',
        updated_at: '',
      }),
    )
    await p1
    expect(store.currentTask?.id).toBe('t-2')
    expect(store.taskLoading).toBe(false)
  })
})
