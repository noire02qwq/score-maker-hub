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
    // Nord Stage 4：红 / 哑光灰 / 柔白（经典 Nord Red 侧边机身与防眩目冷灰面板）
    return {
      common: {
        fontFamily: "'LXGW WenKai', 'PingFang SC', 'Microsoft YaHei', sans-serif",
        fontFamilyMono: "'JetBrains Mono', 'Cascadia Mono', Consolas, monospace",
        primaryColor: '#C8102E',
        primaryColorHover: '#A80D26',
        primaryColorPressed: '#8C0A1F',
        primaryColorSuppl: '#E11D48',
        bodyColor: '#D9DCE2',
        cardColor: '#EBEDF2',
        modalColor: '#EBEDF2',
        popoverColor: '#F2F4F8',
        tableColor: '#EBEDF2',
        inputColor: '#F5F6F9',
        actionColor: '#E0E3EA',
        hoverColor: '#E1E4EC',
        borderColor: '#BEC3CE',
        dividerColor: '#C9CDD8',
        textColorBase: '#181A1F',
        textColor1: '#181A1F',
        textColor2: '#383C46',
        textColor3: '#545966',
        borderRadius: '10px',
      },
      Layout: {
        color: '#D9DCE2',
        headerColor: '#E2E5EC',
        headerBorderColor: '#BEC3CE',
        siderColor: '#B5122B',
        siderBorderColor: '#8B0C20',
      },
      Card: {
        color: '#EBEDF2',
        colorEmbedded: '#DFE2E9',
        borderColor: '#BEC3CE',
        titleTextColor: '#181A1F',
      },
      Menu: {
        itemTextColor: 'rgba(255,255,255,0.88)',
        itemIconColor: 'rgba(255,255,255,0.88)',
        itemTextColorHover: '#FFFFFF',
        itemIconColorHover: '#FFFFFF',
        itemColorHover: 'rgba(255,255,255,0.14)',
        itemColorActive: '#F3F4F7',
        itemColorActiveHover: '#F3F4F7',
        itemColorActiveCollapsed: '#F3F4F7',
        itemTextColorActive: '#B5122B',
        itemIconColorActive: '#B5122B',
        itemTextColorActiveHover: '#9E0D24',
        itemIconColorActiveHover: '#9E0D24',
        itemTextColorChildActive: '#FFFFFF',
        itemIconColorChildActive: '#FFFFFF',
      },
      DataTable: {
        thColor: '#DFE2E9',
        tdColor: '#EBEDF2',
        tdColorHover: '#E3E6EE',
        borderColor: '#C5C9D4',
      },
      Radio: {
        buttonColor: '#DFE2E9',
        buttonColorActive: '#C8102E',
        buttonTextColorActive: '#FFFFFF',
        buttonBorderColor: '#B8BDC9',
      },
      Tabs: {
        barColor: '#C8102E',
        tabTextColorActiveLine: '#C8102E',
        tabTextColorHoverLine: '#A80D26',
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
