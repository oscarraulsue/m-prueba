import { describe, expect, it } from 'vitest'

import { formatMoney } from './formatMoney'

describe('formatMoney', () => {
  it('formats integer cents using the configured locale and currency', () => {
    expect(formatMoney(123456)).toBe('$1,234.56')
  })

  it('formats zero cents', () => {
    expect(formatMoney(0)).toBe('$0.00')
  })

  it('formats large cent values with grouping separators', () => {
    expect(formatMoney(987654321)).toBe('$9,876,543.21')
  })
})
