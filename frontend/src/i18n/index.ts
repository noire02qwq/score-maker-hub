import { createI18n } from 'vue-i18n'
import enUS from './locales/en-US'
import zhCN from './locales/zh-CN'

export type LocaleCode = 'zh-CN' | 'en-US'

export const SUPPORTED_LOCALES: readonly LocaleCode[] = ['zh-CN', 'en-US'] as const
export const LOCALE_STORAGE_KEY = 'smh-locale'

export function normalizeLocale(raw?: string | null): LocaleCode {
  if (!raw) return 'zh-CN'
  const lower = raw.trim().toLowerCase()
  if (lower.startsWith('en')) return 'en-US'
  return 'zh-CN'
}

export function getInitialLocale(): LocaleCode {
  try {
    const stored = localStorage.getItem(LOCALE_STORAGE_KEY)
    if (stored) return normalizeLocale(stored)
  } catch {
    // ignore storage access errors
  }
  return 'zh-CN'
}

export const i18n = createI18n({
  legacy: false,
  globalInjection: false,
  locale: getInitialLocale(),
  fallbackLocale: 'zh-CN',
  messages: {
    'zh-CN': zhCN,
    'en-US': enUS,
  },
})

export function syncDocumentLocale(locale: LocaleCode): void {
  if (typeof document === 'undefined') return
  document.documentElement.lang = locale
  document.title = locale === 'en-US'
    ? 'Score Maker Hub · Multi-Model Transcription Workbench'
    : 'Score Maker Hub · 聚合扒谱工作台'
}

export function setAppLocale(raw: string): LocaleCode {
  const next = normalizeLocale(raw)
  i18n.global.locale.value = next
  try {
    localStorage.setItem(LOCALE_STORAGE_KEY, next)
  } catch {
    // ignore storage access errors
  }
  syncDocumentLocale(next)
  return next
}
