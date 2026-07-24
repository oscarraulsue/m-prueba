import { describe, expect, it } from 'vitest'

import { getErrorMessage } from './dashboardUtils'

describe('dashboardUtils getErrorMessage', () => {
  it('returns the message from Error instances', () => {
    expect(getErrorMessage(new Error('Could not load orders'))).toBe('Could not load orders')
  })

  it('returns a stable fallback for non-Error values', () => {
    expect(getErrorMessage('network failed')).toBe('Unexpected error')
    expect(getErrorMessage(undefined)).toBe('Unexpected error')
  })
})
