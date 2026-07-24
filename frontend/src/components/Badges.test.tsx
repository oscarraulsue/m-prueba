import { render, screen } from '@testing-library/react'
import { describe, expect, it } from 'vitest'

import { ImportanceBadge, OrderStatusBadge, QuestionStatusBadge } from './Badges'
import type { ImportanceLevel, OrderStatus, QuestionStatus } from '../types'

describe('OrderStatusBadge', () => {
  const cases: [OrderStatus, string][] = [
    ['pending', 'Pendiente'],
    ['shipped', 'Enviado'],
    ['delivered', 'Entregado'],
    ['cancelled', 'Cancelado'],
  ]

  it.each(cases)('renders the correct label for status %s', (status, label) => {
    render(<OrderStatusBadge status={status} />)
    expect(screen.getByText(label)).toBeInTheDocument()
  })
})

describe('QuestionStatusBadge', () => {
  const cases: [QuestionStatus, string][] = [
    ['open', 'Abierta'],
    ['resolved', 'Resuelta'],
  ]

  it.each(cases)('renders the correct label for status %s', (status, label) => {
    render(<QuestionStatusBadge status={status} />)
    expect(screen.getByText(label)).toBeInTheDocument()
  })
})

describe('ImportanceBadge', () => {
  const cases: ImportanceLevel[] = ['Critical', 'High', 'Medium', 'Low']

  it.each(cases)('renders the level %s', (level) => {
    render(<ImportanceBadge level={level} />)
    expect(screen.getByText(level)).toBeInTheDocument()
  })
})
