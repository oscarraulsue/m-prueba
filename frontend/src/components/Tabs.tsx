import { useRef, type KeyboardEvent, type ReactNode } from 'react'
import styles from './Tabs.module.css'

export interface TabDefinition {
  id: string
  label: string
  count?: number
  countWarning?: boolean
  panel: ReactNode
}

interface TabsProps {
  tabs: TabDefinition[]
  activeTabId: string
  onChange: (tabId: string) => void
}

// Full WAI-ARIA tabs pattern: tablist/tab/tabpanel roles, aria-selected,
// aria-controls, roving tabindex (active tab is 0, the rest are -1), and
// Arrow-key navigation with Enter/Space activation.
export function Tabs({ tabs, activeTabId, onChange }: TabsProps) {
  const tabRefs = useRef<Record<string, HTMLButtonElement | null>>({})

  const activeIndex = tabs.findIndex((tab) => tab.id === activeTabId)

  function focusTabAt(index: number) {
    const wrapped = (index + tabs.length) % tabs.length
    const nextTab = tabs[wrapped]
    onChange(nextTab.id)
    tabRefs.current[nextTab.id]?.focus()
  }

  function handleKeyDown(event: KeyboardEvent<HTMLButtonElement>) {
    if (event.key === 'ArrowRight') {
      event.preventDefault()
      focusTabAt(activeIndex + 1)
    } else if (event.key === 'ArrowLeft') {
      event.preventDefault()
      focusTabAt(activeIndex - 1)
    } else if (event.key === 'Enter' || event.key === ' ') {
      event.preventDefault()
      onChange(tabs[activeIndex].id)
    }
  }

  return (
    <div>
      <div className={styles.tablist} role="tablist">
        {tabs.map((tab) => {
          const isActive = tab.id === activeTabId
          return (
            <button
              key={tab.id}
              ref={(node) => {
                tabRefs.current[tab.id] = node
              }}
              type="button"
              role="tab"
              id={`tab-${tab.id}`}
              aria-selected={isActive}
              aria-controls={`tabpanel-${tab.id}`}
              tabIndex={isActive ? 0 : -1}
              className={styles.tab}
              onClick={() => onChange(tab.id)}
              onKeyDown={handleKeyDown}
            >
              {tab.label}
              {typeof tab.count === 'number' && (
                <span className={`${styles.countBadge} ${tab.countWarning ? styles.countWarning : ''}`}>
                  {tab.count}
                </span>
              )}
            </button>
          )
        })}
      </div>
      {tabs.map((tab) => (
        <div
          key={tab.id}
          role="tabpanel"
          id={`tabpanel-${tab.id}`}
          aria-labelledby={`tab-${tab.id}`}
          hidden={tab.id !== activeTabId}
        >
          {tab.id === activeTabId && tab.panel}
        </div>
      ))}
    </div>
  )
}
