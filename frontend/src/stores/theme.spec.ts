import { createPinia, setActivePinia } from 'pinia'
import { beforeEach, describe, expect, it } from 'vitest'
import { normalizeThemeMode, useThemeStore } from './theme'

describe('theme store (nord-stage / yamaha-montage)', () => {
  beforeEach(() => {
    localStorage.clear()
    document.documentElement.removeAttribute('data-theme')
    setActivePinia(createPinia())
  })

  it('normalizes legacy and unknown theme values', () => {
    expect(normalizeThemeMode('nord-stage')).toBe('nord-stage')
    expect(normalizeThemeMode('yamaha-montage')).toBe('yamaha-montage')
    expect(normalizeThemeMode('system')).toBe('system')
    expect(normalizeThemeMode('light')).toBe('nord-stage')
    expect(normalizeThemeMode('dark')).toBe('yamaha-montage')
    expect(normalizeThemeMode(null)).toBe('nord-stage')
    expect(normalizeThemeMode('invalid')).toBe('nord-stage')
  })

  it('defaults to nord-stage (Nord Stage 4 red/white/gray)', () => {
    const store = useThemeStore()
    expect(store.mode).toBe('nord-stage')
    expect(store.resolved).toBe('nord-stage')
    expect(store.isDark).toBe(false)
    expect(store.themeOverrides.common?.primaryColor).toBe('#C8102E')
    expect(store.themeOverrides.common?.bodyColor).toBe('#D4D8E0')
    expect(store.themeOverrides.common?.cardColor).toBe('#EAECEF')
    expect(store.themeOverrides.Layout?.siderColor).toBe('#B5122B')
    expect(store.themeOverrides.Layout?.headerColor).toBe('#B5122B')
    expect(store.themeOverrides.Progress?.fillColor).toBe('#C8102E')
    expect(store.themeOverrides.Progress?.railColor).toBe('#C5CAD6')
    expect(store.themeOverrides.common?.fontFamily).toContain('LXGW WenKai')
  })

  it('migrates legacy localStorage values on boot', () => {
    localStorage.setItem('smh-theme-mode', 'dark')
    setActivePinia(createPinia())
    const store = useThemeStore()
    expect(store.mode).toBe('yamaha-montage')
    expect(store.resolved).toBe('yamaha-montage')
    expect(store.isDark).toBe(true)
    expect(store.themeOverrides.common?.primaryColor).toBe('#2998FF')
    expect(store.themeOverrides.common?.bodyColor).toBe('#0B0D11')
    expect(store.themeOverrides.common?.cardColor).toBe('#131720')
  })

  it('toggles quickly between nord-stage and yamaha-montage and updates data-theme', () => {
    const store = useThemeStore()
    store.init()
    expect(document.documentElement.dataset.theme).toBe('nord-stage')

    store.toggleQuick()
    expect(store.mode).toBe('yamaha-montage')
    expect(store.isDark).toBe(true)
    expect(document.documentElement.dataset.theme).toBe('yamaha-montage')
    expect(localStorage.getItem('smh-theme-mode')).toBe('yamaha-montage')

    store.toggleQuick()
    expect(store.mode).toBe('nord-stage')
    expect(store.isDark).toBe(false)
    expect(document.documentElement.dataset.theme).toBe('nord-stage')
  })
})
