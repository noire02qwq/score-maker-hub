import type { GlobalThemeOverrides } from 'naive-ui'
import { defineStore } from 'pinia'
import { computed, ref, watch } from 'vue'

export type ThemeMode = 'light' | 'dark' | 'system'

const STORAGE_KEY = 'smh-theme-mode'

function detectSystemTheme(): 'light' | 'dark' {
  if (typeof window === 'undefined' || !window.matchMedia) return 'light'
  return window.matchMedia('(prefers-color-scheme: dark)').matches ? 'dark' : 'light'
}

export const useThemeStore = defineStore('theme', () => {
  const mode = ref<ThemeMode>((localStorage.getItem(STORAGE_KEY) as ThemeMode) || 'light')
  const systemDark = ref(detectSystemTheme() === 'dark')

  const resolved = computed<'light' | 'dark'>(() => {
    if (mode.value === 'system') return systemDark.value ? 'dark' : 'light'
    return mode.value
  })

  const themeOverrides = computed<GlobalThemeOverrides>(() => {
    const isDark = resolved.value === 'dark'
    return {
      common: {
        fontFamily: "'LXGW WenKai', 'PingFang SC', 'Microsoft YaHei', sans-serif",
        fontFamilyMono: "'JetBrains Mono', 'Cascadia Mono', Consolas, monospace",
        primaryColor: isDark ? '#5B9BD5' : '#2C5E8A',
        primaryColorHover: isDark ? '#73ACE0' : '#234C70',
        primaryColorPressed: isDark ? '#4982B8' : '#1C3D5A',
        bodyColor: isDark ? '#141518' : '#FAF8F4',
        cardColor: isDark ? '#1C1E23' : '#FFFFFF',
        borderColor: isDark ? '#2C3038' : '#E6E0D6',
        borderRadius: '10px',
      },
    }
  })

  function applyDomTheme(next: 'light' | 'dark') {
    document.documentElement.dataset.theme = next
  }

  function setMode(next: ThemeMode) {
    mode.value = next
    localStorage.setItem(STORAGE_KEY, next)
    applyDomTheme(resolved.value)
  }

  function toggleQuick() {
    setMode(resolved.value === 'dark' ? 'light' : 'dark')
  }

  function init() {
    applyDomTheme(resolved.value)
    if (window.matchMedia) {
      const mq = window.matchMedia('(prefers-color-scheme: dark)')
      mq.addEventListener('change', (ev) => {
        systemDark.value = ev.matches
      })
    }
  }

  watch(resolved, (val) => applyDomTheme(val))

  return { mode, resolved, themeOverrides, setMode, toggleQuick, init }
})
