import { useState } from 'react'

import { OrderStatusBadge } from '../../components/Badges'
import { useUpdateOrderStatus } from '../../hooks/useUpdateOrderStatus'
import type { Order, OrderStatus } from '../../types'
import { formatDate } from '../../utils/formatDate'
import { formatMoney } from '../../utils/formatMoney'
import { getOrderTotalCents, orderStatusLabels, validNextOrderStatuses } from '../../utils/orderStatus'
import { getErrorMessage } from './orderDetailUtils'
import ui from '../../styles/ui.module.css'
import styles from './OrderDetailPage.module.css'

export function OrderSummarySection({ order }: { order: Order }) {
  return (
    <section className={styles.panel}>
      <div className={styles.panelHeader}>
        <div>
          <span className={styles.eyebrow}>Detalle de la orden</span>
          <h1>{order.id}</h1>
        </div>
        {/*
          key={order.status} forces OrderStatusControl to remount whenever
          the order's status changes. Without it, the internal
          `selectedStatus` state (initialized once from nextStatuses[0])
          goes stale after a successful transition: the <select> would
          keep offering the PREVIOUS status's options, and submitting
          without re-selecting would send an already-illegal transition
          (422). This was the most impactful bug found during review.
        */}
        <OrderStatusControl key={order.status} order={order} />
      </div>

      <div className={styles.summaryGrid}>
        <div>
          <span>Comprador</span>
          <strong>{order.buyer.name}</strong>
          <small className={styles.mutedSmall}>{order.buyer.email}</small>
        </div>
        <div>
          <span>Estado</span>
          <OrderStatusBadge status={order.status} />
        </div>
        <div>
          <span>Fecha</span>
          <strong>{formatDate(order.createdAt)}</strong>
        </div>
        <div>
          <span>Total</span>
          <strong>{formatMoney(getOrderTotalCents(order.items))}</strong>
        </div>
      </div>
    </section>
  )
}

function OrderStatusControl({ order }: { order: Order }) {
  const nextStatuses = validNextOrderStatuses[order.status]
  const [selectedStatus, setSelectedStatus] = useState<OrderStatus>(nextStatuses[0] ?? order.status)
  const updateStatus = useUpdateOrderStatus()

  const errorMessage = updateStatus.isError ? getErrorMessage(updateStatus.error) : ''

  if (nextStatuses.length === 0) {
    return <span className={styles.mutedNote}>Sin transiciones disponibles</span>
  }

  return (
    <form
      className={styles.statusControl}
      onSubmit={(event) => {
        event.preventDefault()
        updateStatus.mutate({ orderId: order.id, status: selectedStatus })
      }}
    >
      <label className={styles.field}>
        Cambiar estado
        <select
          className={styles.select}
          value={selectedStatus}
          onChange={(event) => setSelectedStatus(event.target.value as OrderStatus)}
        >
          {nextStatuses.map((status) => (
            <option key={status} value={status}>
              {orderStatusLabels[status]}
            </option>
          ))}
        </select>
      </label>
      <button className={ui.primaryButton} disabled={updateStatus.isPending} type="submit">
        {updateStatus.isPending ? 'Actualizando...' : 'Actualizar'}
      </button>
      {errorMessage && <small className={ui.inlineError}>{errorMessage}</small>}
    </form>
  )
}
