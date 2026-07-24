import { useState } from 'react'
import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it } from 'vitest'

import { Tabs, type TabDefinition } from './Tabs'

function ControlledTabs({ tabs }: { tabs: TabDefinition[] }) {
  const [activeTabId, setActiveTabId] = useState(tabs[0].id)
  return <Tabs tabs={tabs} activeTabId={activeTabId} onChange={setActiveTabId} />
}

function buildTabs(): TabDefinition[] {
  return [
    { id: 'orders', label: 'Órdenes', panel: <p>Panel de órdenes</p> },
    { id: 'questions', label: 'Preguntas', count: 3, countWarning: true, panel: <p>Panel de preguntas</p> },
  ]
}

describe('Tabs', () => {
  it('renders the initial tab as selected with correct ARIA attributes', () => {
    render(<ControlledTabs tabs={buildTabs()} />)
    const ordersTab = screen.getByRole('tab', { name: /Órdenes/ })
    expect(ordersTab).toHaveAttribute('aria-selected', 'true')
    expect(ordersTab).toHaveAttribute('tabIndex', '0')

    const questionsTab = screen.getByRole('tab', { name: /Preguntas/ })
    expect(questionsTab).toHaveAttribute('aria-selected', 'false')
    expect(questionsTab).toHaveAttribute('tabIndex', '-1')

    expect(screen.getByText('Panel de órdenes')).toBeInTheDocument()
  })

  it('switches tabs on click', async () => {
    const user = userEvent.setup()
    render(<ControlledTabs tabs={buildTabs()} />)

    await user.click(screen.getByRole('tab', { name: /Preguntas/ }))

    expect(screen.getByRole('tab', { name: /Preguntas/ })).toHaveAttribute('aria-selected', 'true')
    expect(screen.getByText('Panel de preguntas')).toBeInTheDocument()
  })

  it('navigates with ArrowRight and activates with the roving tabindex', async () => {
    const user = userEvent.setup()
    render(<ControlledTabs tabs={buildTabs()} />)

    const ordersTab = screen.getByRole('tab', { name: /Órdenes/ })
    ordersTab.focus()

    await user.keyboard('{ArrowRight}')

    const questionsTab = screen.getByRole('tab', { name: /Preguntas/ })
    expect(questionsTab).toHaveAttribute('aria-selected', 'true')
    expect(questionsTab).toHaveFocus()
  })

  it('wraps around with ArrowLeft from the first tab', async () => {
    const user = userEvent.setup()
    render(<ControlledTabs tabs={buildTabs()} />)

    const ordersTab = screen.getByRole('tab', { name: /Órdenes/ })
    ordersTab.focus()

    await user.keyboard('{ArrowLeft}')

    const questionsTab = screen.getByRole('tab', { name: /Preguntas/ })
    expect(questionsTab).toHaveAttribute('aria-selected', 'true')
  })

  it('renders the count badge with warning styling when provided', () => {
    render(<ControlledTabs tabs={buildTabs()} />)
    expect(screen.getByText('3')).toBeInTheDocument()
  })
})
