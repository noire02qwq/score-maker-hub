import type { GlobalThemeOverrides } from 'naive-ui'
import { defineStore } from 'pinia'
import { computed, ref, watch } from 'vue'

export type ThemeMode = 'nord-stage' | 'yamaha-montage' | 'system'
export type ResolvedTheme = 'nord-stage' | 'yamaha-montage'

const STORAGE_KEY = 'smh-theme-mode'

export function normalizeThemeMode(raw: string | null | undefined): ThemeMode {
  switch ((raw ?? '').trim().toLowerCase()) {
    case 'yamaha-montage':
    case 'dark':
      return 'yamaha-montage'
    case 'system':
      return 'system'
    case 'nord-stage':
    case 'light':
    default:
      return 'nord-stage'
  }
}

function detectSystemTheme(): ResolvedTheme {
  if (typeof window === 'undefined' || !window.matchMedia) return 'nord-stage'
  return window.matchMedia('(prefers-color-scheme: dark)').matches ? 'yamaha-montage' : 'nord-stage'
}

export const useThemeStore = defineStore('theme', () => {
  const mode = ref<ThemeMode>(normalizeThemeMode(localStorage.getItem(STORAGE_KEY)))
  const systemDark = ref(detectSystemTheme() === 'yamaha-montage')

  const resolved = computed<ResolvedTheme>(() => {
    if (mode.value === 'system') return systemDark.value ? 'yamaha-montage' : 'nord-stage'
    return mode.value
  })

  const isDark = computed(() => resolved.value === 'yamaha-montage')

  const themeOverrides = computed<GlobalThemeOverrides>(() => {
    if (isDark.value) {
      // Yamaha Montage M8x：黑 / 蓝 / 白（Super Knob 蓝光与哑光曜石黑机身）
      return {
        common: {
          fontFamily: "'LXGW WenKai', 'PingFang SC', 'Microsoft YaHei', sans-serif",
          fontFamilyMono: "'JetBrains Mono', 'Cascadia Mono', Consolas, monospace",
          primaryColor: '#2998FF',
          primaryColorHover: '#4DAEFF',
          primaryColorPressed: '#197CE0',
          primaryColorSuppl: '#38BDF8',
          bodyColor: '#0B0D11',
          cardColor: '#131720',
          modalColor: '#131720',
          popoverColor: '#1A202C',
          borderColor: '#263042',
          dividerColor: '#263042',
          textColorBase: '#F4F7FB',
          textColor1: '#F4F7FB',
          textColor2: '#CBD5E1',
          textColor3: '#94A3B8',
          borderRadius: '10px',
        },
      }
    }
    // Nord Stage 4：红 / 白 / 灰（经典 Nord Red 面板与纯净白/冷灰分组）
    return {
      common: {
        fontFamily: "'LXGW WenKai', 'PingFang SC', 'Microsoft YaHei', sans-serif",
        fontFamilyMono: "'JetBrains Mono', 'Cascadia Mono', Consolas, monospace",
        primaryColor: '#C8102E',
        primaryColorHover: '#A80D26',
        primaryColorPressed: '#8C0A1F',
        primaryColorSuppl: '#E11D48',
        bodyColor: '#F5F5F4',
        cardColor: '#FFFFFF',
        modalColor: '#FFFFFF',
        popoverColor: '#FFFFFF',
        borderColor: '#D8D8DC',
        dividerColor: '#E4E4E7',
        textColorBase: '#18181B',
        textColor1: '#18181B',
        textColor2: '#3F3F46',
        textColor3: '#52525B',
        borderRadius: '10px',
      },
    }
  })

  function applyDomTheme(next: ResolvedTheme) {
    document.documentElement.dataset.theme = next
  }

  function setMode(next: ThemeMode) {
    const normalized = normalizeThemeMode(next)
    mode.value = normalized
    localStorage.setItem(STORAGE_KEY, normalized)
    applyDomTheme(resolved.value)
  }

  function toggleQuick() {
    setMode(resolved.value === 'yamaha-montage' ? 'nord-stage' : 'yamaha-montage')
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

  return { mode, resolved, isDark, themeOverrides, setMode, toggleQuick, init }
})
