import { useMemo, useState, type FormEvent } from 'react'
import { useNavigate } from 'react-router-dom'

import { EmptyState, ErrorState, PageLoader } from '../../components/StateViews'
import { OrderStatusBadge } from '../../components/Badges'
import { useSellerOrders } from '../../hooks/useSellerOrders'
import type { OrderStatus } from '../../types'
import { formatMoney } from '../../utils/formatMoney'
import { getOrderTotalCents, orderStatusLabels } from '../../utils/orderStatus'
import { getErrorMessage } from './dashboardUtils'
import ui from '../../styles/ui.module.css'
import styles from './DashboardPage.module.css'

interface OrdersTabProps {
  sellerId: string
}

export function OrdersTab({ sellerId }: OrdersTabProps) {
  const [status, setStatus] = useState<OrderStatus | ''>('')
  const [buyer, setBuyer] = useState('')
  const [from, setFrom] = useState('')
  const [to, setTo] = useState('')
  const navigate = useNavigate()

  const filters = useMemo(
    () => ({
      ...(status ? { status } : {}),
      ...(buyer ? { buyer } : {}),
      ...(from ? { from } : {}),
      ...(to ? { to } : {}),
    }),
    [status, buyer, from, to],
  )

  const ordersQuery = useSellerOrders(sellerId, filters)

  function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
  }

  function clearFilters() {
    setStatus('')
    setBuyer('')
    setFrom('')
    setTo('')
  }

  return (
    <div>
      <form className={styles.filtersForm} onSubmit={handleSubmit}>
        <label>
          Estado
          <select value={status} onChange={(event) => setStatus(event.target.value as OrderStatus | '')}>
            <option value="">Todos</option>
            {(Object.keys(orderStatusLabels) as OrderStatus[]).map((key) => (
              <option key={key} value={key}>
                {orderStatusLabels[key]}
              </option>
            ))}
          </select>
        </label>
        <label>
          Comprador
          <input value={buyer} onChange={(event) => setBuyer(event.target.value)} placeholder="Nombre del comprador" />
        </label>
        <label>
          Desde
          <input type="date" value={from} onChange={(event) => setFrom(event.target.value)} />
        </label>
        <label>
          Hasta
          <input type="date" value={to} onChange={(event) => setTo(event.target.value)} />
        </label>
        <div className={styles.filterActions}>
          <button type="button" className={ui.ghostButton} onClick={clearFilters}>
            Limpiar
          </button>
          <button type="button" onClick={() => ordersQuery.refetch()}>
            Refresh
          </button>
        </div>
      </form>

      {ordersQuery.isLoading && <PageLoader message="Cargando órdenes del vendedor..." />}

      {ordersQuery.isError && (
        <ErrorState
          title="No se pudieron cargar las órdenes"
          message={getErrorMessage(ordersQuery.error)}
          action={
            <button type="button" onClick={() => ordersQuery.refetch()}>
              Reintentar
            </button>
          }
        />
      )}

      {ordersQuery.data && ordersQuery.data.length === 0 && (
        <EmptyState title="No se encontraron órdenes" message="Ajusta los filtros o espera nuevas ventas." />
      )}

      {ordersQuery.data && ordersQuery.data.length > 0 && (
        <div className={styles.tableWrap}>
          <table aria-label="Órdenes del vendedor">
            <thead>
              <tr>
                <th>Orden</th>
                <th>Comprador</th>
                <th>Estado</th>
                <th className={styles.numericCell}>Total</th>
              </tr>
            </thead>
            <tbody>
              {ordersQuery.data.map((order) => (
                <tr
                  key={order.id}
                  className={styles.clickableRow}
                  onClick={() => navigate(`/orders/${order.id}`)}
                >
                  <td data-label="Orden">{order.id}</td>
                  <td data-label="Comprador">{order.buyer.name}</td>
                  <td data-label="Estado">
                    <OrderStatusBadge status={order.status} />
                  </td>
                  <td className={styles.numericCell} data-label="Total">
                    {formatMoney(getOrderTotalCents(order.items))}
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}
    </div>
  )
}
