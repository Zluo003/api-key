import { beforeEach, describe, expect, it, vi } from 'vitest'

const localeRef = vi.hoisted(() => ({ current: 'en' }))

vi.mock('@/i18n', () => ({
  i18n: { global: { t: (key: string) => key } },
  getLocale: () => localeRef.current
}))

import { formatCurrency } from '../format'

describe('formatCurrency', () => {
  beforeEach(() => {
    localeRef.current = 'en'
  })

  it('defaults to CNY with narrow ¥ symbol in both en and zh locales', () => {
    localeRef.current = 'en'
    expect(formatCurrency(1.25)).toBe('¥1.25')
    expect(formatCurrency(0)).toBe('¥0.00')

    localeRef.current = 'zh'
    expect(formatCurrency(1.25)).toBe('¥1.25')
  })

  it('falls back to ¥0.00 for nullish amounts', () => {
    expect(formatCurrency(null)).toBe('¥0.00')
    expect(formatCurrency(undefined)).toBe('¥0.00')
  })

  it('uses 6 fraction digits for very small positive amounts', () => {
    expect(formatCurrency(0.001234)).toBe('¥0.001234')
  })

  it('respects an explicit currency override', () => {
    expect(formatCurrency(12.5, 'USD')).toBe('$12.50')
  })
})
