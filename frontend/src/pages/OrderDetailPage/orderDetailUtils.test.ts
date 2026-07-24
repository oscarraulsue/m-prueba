import { describe, expect, it } from 'vitest'

import { getErrorMessage } from './orderDetailUtils'

describe('orderDetailUtils getErrorMessage', () => {
  it('returns the message from Error instances', () => {
    expect(getErrorMessage(new Error('Order detail failed'))).toBe('Order detail failed')
  })

  it('returns a stable fallback for non-Error values', () => {
    expect(getErrorMessage('network failed')).toBe('Unexpected error')
    expect(getErrorMessage(undefined)).toBe('Unexpected error')
  })
})
