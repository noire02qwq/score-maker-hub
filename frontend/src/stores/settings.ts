import { defineStore } from 'pinia'
import { computed, ref } from 'vue'
import {
  cancelWeightDownload,
  fetchCapabilities,
  fetchModelWeights,
  fetchSettings,
  probeCudaApi,
  startDownloadAllWeights,
  startWeightDownload,
  updateSettings,
  type CudaInfo,
  type ModelSpec,
  type SettingsResponse,
  type UpdateSettingsPayload,
  type WeightStatus,
} from '../api/client'
import { normalizeLocale, setAppLocale } from '../i18n'
import { normalizeThemeMode, useThemeStore } from './theme'

export const useSettingsStore = defineStore('settings', () => {
  const settings = ref<SettingsResponse | null>(null)
  const models = ref<ModelSpec[]>([])
  const cuda = ref<CudaInfo | null>(null)
  const downloadLinks = ref<Record<string, string>>({})
  const weights = ref<WeightStatus[]>([])
  const modelsDir = ref('')
  const loading = ref(false)
  const probingCuda = ref(false)
  const error = ref<string | null>(null)

  let pollTimer: number | null = null

  const hfTokenConfigured = computed(() => Boolean(settings.value?.hf_token_configured))
  const cudaAvailable = computed(() => Boolean(cuda.value?.available))
  const readyWeightsCount = computed(
    () => weights.value.filter((w) => w.status === 'ready' || w.status === 'builtin').length,
  )
  const hasDownloadingWeight = computed(() => weights.value.some((w) => w.status === 'downloading'))

  function syncThemeFromSettings(next: SettingsResponse) {
    const themeStore = useThemeStore()
    themeStore.setMode(normalizeThemeMode(next.theme))
  }

  function syncLocaleFromSettings(next: SettingsResponse) {
    if (next.locale) {
      setAppLocale(normalizeLocale(next.locale))
    }
  }

  async function refreshCapabilities() {
    const caps = await fetchCapabilities()
    models.value = caps.models ?? []
    cuda.value = caps.cuda ?? null
    if (caps.download_links) {
      downloadLinks.value = caps.download_links
    }
  }

  async function refreshWeights() {
    const resp = await fetchModelWeights()
    modelsDir.value = resp.models_dir ?? ''
    weights.value = resp.weights ?? []
    if (hasDownloadingWeight.value) {
      startWeightPolling()
    } else {
      stopWeightPolling()
    }
  }

  async function loadAll() {
    loading.value = true
    error.value = null
    try {
      const [s] = await Promise.all([fetchSettings(), refreshCapabilities(), refreshWeights()])
      settings.value = s
      syncThemeFromSettings(s)
      syncLocaleFromSettings(s)
    } catch (e) {
      error.value = e instanceof Error ? e.message : String(e)
    } finally {
      loading.value = false
    }
  }

  async function saveSettings(payload: UpdateSettingsPayload) {
    error.value = null
    const updated = await updateSettings(payload)
    settings.value = updated
    if (payload.theme) {
      syncThemeFromSettings(updated)
    }
    if (payload.locale) {
      syncLocaleFromSettings(updated)
    }
    await Promise.all([refreshCapabilities(), refreshWeights()])
    return updated
  }

  async function clearHfToken() {
    return saveSettings({ clear_hf_token: true })
  }

  async function probeCuda() {
    probingCuda.value = true
    error.value = null
    try {
      const resp = await probeCudaApi()
      cuda.value = {
        available: resp.available,
        reason: resp.reason,
        host: resp.host,
        torch: resp.torch,
      }
      if (resp.download_links) {
        downloadLinks.value = resp.download_links
      }
      return resp
    } finally {
      probingCuda.value = false
    }
  }

  async function downloadWeight(id: string, source: 'hf-mirror' | 'hf') {
    await startWeightDownload(id, source)
    await refreshWeights()
    startWeightPolling()
  }

  async function cancelWeight(id: string) {
    await cancelWeightDownload(id)
    await refreshWeights()
  }

  async function downloadAllWeights(source: 'hf-mirror' | 'hf') {
    const result = await startDownloadAllWeights(source)
    await refreshWeights()
    if (result.started.length > 0) {
      startWeightPolling()
    }
    return result
  }

  function startWeightPolling() {
    if (pollTimer !== null || typeof window === 'undefined') return
    pollTimer = window.setInterval(() => {
      void refreshWeights().catch(() => {
        stopWeightPolling()
      })
    }, 1500)
  }

  function stopWeightPolling() {
    if (pollTimer !== null && typeof window !== 'undefined') {
      window.clearInterval(pollTimer)
      pollTimer = null
    }
  }

  return {
    settings,
    models,
    cuda,
    downloadLinks,
    weights,
    modelsDir,
    loading,
    probingCuda,
    error,
    hfTokenConfigured,
    cudaAvailable,
    readyWeightsCount,
    hasDownloadingWeight,
    loadAll,
    refreshCapabilities,
    refreshWeights,
    saveSettings,
    clearHfToken,
    probeCuda,
    downloadWeight,
    cancelWeight,
    downloadAllWeights,
    stopWeightPolling,
  }
})
