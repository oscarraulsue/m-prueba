import { describe, expect, it } from 'vitest'

import { getOrderTotalCents, orderStatusLabels, validNextOrderStatuses } from './orderStatus'

describe('orderStatus helpers', () => {
  it('exposes exact labels for every order status', () => {
    expect(orderStatusLabels).toEqual({
      pending: 'Pendiente',
      shipped: 'Enviado',
      delivered: 'Entregado',
      cancelled: 'Cancelado',
    })
  })

  it('allows pending orders to become shipped', () => {
    expect(validNextOrderStatuses.pending).toContain('shipped')
  })

  it('does not allow delivered orders to return to pending', () => {
    expect(validNextOrderStatuses.delivered).not.toContain('pending')
  })

  it('totals order items in integer cents', () => {
    expect(getOrderTotalCents([
      { quantity: 2, unitPriceCents: 1599 },
      { quantity: 1, unitPriceCents: 2500 },
      { quantity: 3, unitPriceCents: 333 },
    ])).toBe(6697)
  })
})
