import { createContext, useContext, useMemo, useState, type ReactNode } from 'react'

import { DEMO_SELLERS, type DemoSeller } from '../const/users'

interface SessionContextValue {
  seller: DemoSeller | { id: ''; name: '' }
  login: (sellerId: string) => boolean
  logout: () => void
}

const SessionContext = createContext<SessionContextValue | null>(null)

const EMPTY_SELLER = { id: '' as const, name: '' as const }

// The session intentionally does NOT persist across refresh — no fake
// tokens are stashed in localStorage. Real auth would replace this
// context's internals, not the components that consume it.
export function SessionProvider({ children }: { children: ReactNode }) {
  const [seller, setSeller] = useState<DemoSeller | typeof EMPTY_SELLER>(EMPTY_SELLER)

  const value = useMemo<SessionContextValue>(
    () => ({
      seller,
      login: (sellerId: string) => {
        const found = DEMO_SELLERS.find((s) => s.id === sellerId)
        if (!found) return false
        setSeller(found)
        return true
      },
      logout: () => setSeller(EMPTY_SELLER),
    }),
    [seller],
  )

  return <SessionContext.Provider value={value}>{children}</SessionContext.Provider>
}

export function useSession() {
  const ctx = useContext(SessionContext)
  if (!ctx) {
    throw new Error('useSession must be used within a SessionProvider')
  }
  return ctx
}
