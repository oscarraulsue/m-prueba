import { render, screen } from '@testing-library/react'
import { describe, expect, it } from 'vitest'

import { EmptyState, ErrorState, PageLoader } from './StateViews'

describe('PageLoader', () => {
  it('renders the loading message', () => {
    render(<PageLoader message="Cargando órdenes del vendedor..." />)
    expect(screen.getByText('Cargando órdenes del vendedor...')).toBeInTheDocument()
    expect(screen.getByRole('status')).toBeInTheDocument()
  })
})

describe('ErrorState', () => {
  it('renders title, message, and optional action', () => {
    render(
      <ErrorState
        title="No se pudieron cargar las órdenes"
        message="Intenta de nuevo"
        action={<button>Reintentar</button>}
      />,
    )
    expect(screen.getByRole('alert')).toBeInTheDocument()
    expect(screen.getByText('No se pudieron cargar las órdenes')).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Reintentar' })).toBeInTheDocument()
  })
})

describe('EmptyState', () => {
  it('renders title and message without an action', () => {
    render(<EmptyState title="No hay preguntas pendientes" message="Todavía no hay preguntas del comprador." />)
    expect(screen.getByText('No hay preguntas pendientes')).toBeInTheDocument()
  })
})
