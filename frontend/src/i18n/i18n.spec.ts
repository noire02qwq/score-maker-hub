import { beforeEach, describe, expect, it } from 'vitest'
import { i18n, LOCALE_STORAGE_KEY, normalizeLocale, setAppLocale } from './index'
import enUS from './locales/en-US'
import zhCN from './locales/zh-CN'

function collectLeafEntries(obj: unknown, prefix = ''): Map<string, string> {
  const out = new Map<string, string>()
  if (Array.isArray(obj)) {
    obj.forEach((item, idx) => {
      const key = `${prefix}[${idx}]`
      if (typeof item === 'string') {
        out.set(key, item)
      } else {
        for (const [k, v] of collectLeafEntries(item, key)) out.set(k, v)
      }
    })
    return out
  }
  if (obj && typeof obj === 'object') {
    for (const [k, v] of Object.entries(obj as Record<string, unknown>)) {
      const key = prefix ? `${prefix}.${k}` : k
      if (typeof v === 'string') {
        out.set(key, v)
      } else {
        for (const [ck, cv] of collectLeafEntries(v, key)) out.set(ck, cv)
      }
    }
  }
  return out
}

describe('i18n', () => {
  beforeEach(() => {
    localStorage.clear()
    setAppLocale('zh-CN')
  })

  it('maintains identical leaf key sets with no empty strings between zh-CN and en-US', () => {
    const zh = collectLeafEntries(zhCN)
    const en = collectLeafEntries(enUS)

    const missingInEn = [...zh.keys()].filter((k) => !en.has(k))
    const extraInEn = [...en.keys()].filter((k) => !zh.has(k))
    const emptyZh = [...zh.entries()].filter(([, v]) => v.trim() === '').map(([k]) => k)
    const emptyEn = [...en.entries()].filter(([, v]) => v.trim() === '').map(([k]) => k)

    expect(missingInEn).toEqual([])
    expect(extraInEn).toEqual([])
    expect(emptyZh).toEqual([])
    expect(emptyEn).toEqual([])
  })

  it('normalizes locale values safely', () => {
    expect(normalizeLocale('zh-CN')).toBe('zh-CN')
    expect(normalizeLocale('zh')).toBe('zh-CN')
    expect(normalizeLocale('en-US')).toBe('en-US')
    expect(normalizeLocale('en-GB')).toBe('en-US')
    expect(normalizeLocale('  EN  ')).toBe('en-US')
    expect(normalizeLocale('')).toBe('zh-CN')
    expect(normalizeLocale(undefined)).toBe('zh-CN')
    expect(normalizeLocale('fr-FR')).toBe('zh-CN')
  })

  it('updates reactive locale, storage, and document lang', () => {
    const next = setAppLocale('en-US')
    expect(next).toBe('en-US')
    expect(i18n.global.locale.value).toBe('en-US')
    expect(localStorage.getItem(LOCALE_STORAGE_KEY)).toBe('en-US')
    expect(document.documentElement.lang).toBe('en-US')

    setAppLocale('zh-CN')
    expect(i18n.global.locale.value).toBe('zh-CN')
    expect(localStorage.getItem(LOCALE_STORAGE_KEY)).toBe('zh-CN')
    expect(document.documentElement.lang).toBe('zh-CN')
  })
})
