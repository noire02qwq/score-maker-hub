import { defineStore } from 'pinia'
import { computed, ref } from 'vue'
import {
  deleteTaskApi,
  fetchDashboard,
  fetchTasks,
  reorderQueueApi,
  startTaskApi,
  stopTaskApi,
  type DashboardCounts,
  type DashboardResponse,
  type Task,
  type TaskTab,
} from '../api/client'

export const useTasksStore = defineStore('tasks', () => {
  const dashboard = ref<DashboardResponse | null>(null)
  const counts = ref<DashboardCounts>({ all: 0, draft: 0, queue: 0, completed: 0 })
  const tasks = ref<Task[]>([])
  const activeTab = ref<TaskTab>('all')
  const loading = ref(false)
  const dashboardLoading = ref(false)
  const error = ref<string | null>(null)

  let pollTimer: number | null = null

  const hasActiveQueue = computed(() => counts.value.queue > 0)

  async function loadDashboard(silent = false) {
    if (!silent && !dashboard.value) {
      dashboardLoading.value = true
    }
    error.value = null
    try {
      const data = await fetchDashboard()
      dashboard.value = data
      counts.value = data.counts
      if (data.counts.queue > 0) {
        startPolling()
      } else {
        stopPolling()
      }
      return data
    } finally {
      if (!silent) {
        dashboardLoading.value = false
      }
    }
  }

  async function loadTasks(tab: TaskTab = activeTab.value, silent = false) {
    activeTab.value = tab
    if (!silent) {
      loading.value = true
    }
    error.value = null
    try {
      const resp = await fetchTasks(tab)
      tasks.value = resp.tasks ?? []
      counts.value = resp.counts
      if (resp.counts.queue > 0) {
        startPolling()
      } else {
        stopPolling()
      }
      return resp
    } finally {
      if (!silent) {
        loading.value = false
      }
    }
  }

  async function refreshCurrent() {
    await Promise.all([loadTasks(activeTab.value), loadDashboard()])
  }

  async function startTask(id: string) {
    await startTaskApi(id)
    await refreshCurrent()
  }

  async function stopTask(id: string) {
    await stopTaskApi(id)
    await refreshCurrent()
  }

  async function reorderQueue(queuedIds: string[]) {
    await reorderQueueApi(queuedIds)
    await refreshCurrent()
  }

  async function deleteTask(id: string, deleteFiles: boolean) {
    await deleteTaskApi(id, deleteFiles)
    await refreshCurrent()
  }

  function startPolling() {
    if (pollTimer !== null || typeof window === 'undefined') return
    pollTimer = window.setInterval(() => {
      void Promise.all([loadTasks(activeTab.value, true), loadDashboard(true)]).catch(() => {
        stopPolling()
      })
    }, 1500)
  }

  function stopPolling() {
    if (pollTimer !== null && typeof window !== 'undefined') {
      window.clearInterval(pollTimer)
      pollTimer = null
    }
  }

  return {
    dashboard,
    counts,
    tasks,
    activeTab,
    loading,
    dashboardLoading,
    error,
    hasActiveQueue,
    loadDashboard,
    loadTasks,
    startTask,
    stopTask,
    reorderQueue,
    deleteTask,
    startPolling,
    stopPolling,
  }
})
