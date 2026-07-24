import { describe, expect, it } from 'vitest'

import { formatDate } from './formatDate'

describe('formatDate', () => {
  it('formats a known order timestamp', () => {
    expect(formatDate('2026-07-06T07:30:10.500Z')).toBe('Jul 6, 2026, 7:30 AM')
  })

  it('formats a known early-year timestamp', () => {
    expect(formatDate('2024-01-02T03:04:05.000Z')).toBe('Jan 2, 2024, 3:04 AM')
  })
})
