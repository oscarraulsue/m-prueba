import { lazy, Suspense } from 'react'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { BrowserRouter, Navigate, Route, Routes } from 'react-router-dom'

import { AppShell } from './components/AppShell'
import { Navbar } from './components/Navbar'
import { ErrorState, PageLoader } from './components/StateViews'
import { SessionProvider, useSession } from './context/SessionContext'
import ui from './styles/ui.module.css'

const 
DashboardPage = lazy(() => import('./pages/DashboardPage/DashboardPage'))
const LoginPage = lazy(() => import('./pages/LoginPage/LoginPage'))
const OrderDetailPage = lazy(() => import('./pages/OrderDetailPage/OrderDetailPage'))

const queryClient = new QueryClient({
  defaultOptions: {
    queries: {
      retry: 1,
      refetchOnWindowFocus: false,
    },
  },
})

function AppRoutes() {
  return (
    <Routes>
      <Route path="/" element={<DashboardPage />} />
      <Route path="/orders/:orderId" element={<OrderDetailPage />} />
      <Route path="/login" element={<Navigate to="/" replace />} />
      <Route path="*" element={<NotFoundPage />} />
    </Routes>
  )
}

function NotFoundPage() {
  return (
    <main className={`${ui.pageGrid} ${ui.singleColumn}`}>
      <ErrorState
        title="Página no encontrada"
        message="La ruta del dashboard solicitada no existe."
      />
    </main>
  )
}

export default function App() {
  return (
    <QueryClientProvider client={queryClient}>
      <BrowserRouter>
        <SessionProvider>
          <AppContent />
        </SessionProvider>
      </BrowserRouter>
    </QueryClientProvider>
  )
}

function AppContent() {
  const { seller, logout } = useSession()

  if (!seller.id) {
    return (
      <Suspense fallback={<PageLoader message="Preparando inicio de sesión..." />}>
        <Navbar />
        <AppShell>
          <LoginPage />
        </AppShell>
      </Suspense>
    )
  }

  return (
    <Suspense fallback={<PageLoader message="Preparando ruta..." />}>
      <Navbar sellerName={seller.name} onLogout={logout} />
      <AppShell>
        <AppRoutes />
      </AppShell>
    </Suspense>
  )
}
