import { createPinia, setActivePinia } from 'pinia'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { useTasksStore } from './tasks'

function jsonResp(data: unknown, status = 200) {
  return new Response(JSON.stringify(data), {
    status,
    headers: { 'Content-Type': 'application/json' },
  })
}

describe('tasks store', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
    vi.restoreAllMocks()
  })

  it('loads dashboard counts and recent groups', async () => {
    vi.spyOn(globalThis, 'fetch').mockImplementation(async (input) => {
      if (String(input).endsWith('/api/v1/dashboard')) {
        return jsonResp({
          counts: { all: 4, draft: 1, queue: 2, completed: 1 },
          recent: {
            draft: [{ id: 'd1', name: 'Draft Song', model_id: 'duet', status: 'draft' }],
            queue: [{ id: 'q1', name: 'Running Song', model_id: 'transkun', status: 'running', progress: 45 }],
            completed: [{ id: 'c1', name: 'Done Song', model_id: 'bytedance', status: 'completed', progress: 100 }],
          },
          running: { id: 'q1', name: 'Running Song', model_id: 'transkun', status: 'running', progress: 45 },
        })
      }
      return jsonResp({}, 404)
    })

    const store = useTasksStore()
    await store.loadDashboard()
    expect(store.counts.draft).toBe(1)
    expect(store.counts.queue).toBe(2)
    expect(store.counts.completed).toBe(1)
    expect(store.dashboard?.running?.id).toBe('q1')
    store.stopPolling()
  })

  it('calls start, stop, reorder, and delete with delete_files flag', async () => {
    const calls: string[] = []
    vi.spyOn(globalThis, 'fetch').mockImplementation(async (input, init) => {
      calls.push(`${init?.method ?? 'GET'} ${String(input)}`)
      if (String(input).includes('/api/v1/tasks?tab=')) {
        return jsonResp({ tab: 'queue', counts: { all: 2, draft: 0, queue: 2, completed: 0 }, tasks: [] })
      }
      if (String(input).endsWith('/api/v1/dashboard')) {
        return jsonResp({ counts: { all: 2, draft: 0, queue: 2, completed: 0 }, recent: { draft: [], queue: [], completed: [] }, running: null })
      }
      return jsonResp({ ok: true })
    })

    const store = useTasksStore()
    await store.startTask('t1')
    await store.stopTask('t1')
    await store.reorderQueue(['t3', 't2'])
    await store.deleteTask('t2', false)
    await store.deleteTask('t3', true)

    expect(calls.some((c) => c.includes('POST /api/v1/tasks/t1/start'))).toBe(true)
    expect(calls.some((c) => c.includes('POST /api/v1/tasks/t1/stop'))).toBe(true)
    expect(calls.some((c) => c.includes('PUT /api/v1/queue/reorder'))).toBe(true)
    expect(calls.some((c) => c.includes('DELETE /api/v1/tasks/t2?delete_files=false'))).toBe(true)
    expect(calls.some((c) => c.includes('DELETE /api/v1/tasks/t3?delete_files=true'))).toBe(true)
  })
})
