import { describe, expect, it } from 'vitest'
import { formatTokenPricePerMillion } from '../usagePricing'

describe('formatTokenPricePerMillion', () => {
  it('formats token price per million tokens with ¥ by default', () => {
    expect(formatTokenPricePerMillion(3, 1_000_000)).toBe('¥3.0000')
    expect(formatTokenPricePerMillion(0.015, 10_000, { fractionDigits: 2 })).toBe('¥1.50')
  })

  it('omits currency symbol when withCurrencySymbol is false', () => {
    expect(formatTokenPricePerMillion(3, 1_000_000, { withCurrencySymbol: false })).toBe('3.0000')
  })

  it('returns emptyValue for invalid inputs', () => {
    expect(formatTokenPricePerMillion(null, 1_000_000)).toBe('-')
    expect(formatTokenPricePerMillion(1, 0, { emptyValue: 'N/A' })).toBe('N/A')
  })
})
