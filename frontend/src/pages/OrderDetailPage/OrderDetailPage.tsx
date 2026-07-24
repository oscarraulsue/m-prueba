import { Link, useParams } from 'react-router-dom'

import { EmptyState, ErrorState, PageLoader } from '../../components/StateViews'
import { useSession } from '../../context/SessionContext'
import { useOrder } from '../../hooks/useOrder'
import { OrderItemsSection } from './OrderItemsSection'
import { OrderQuestionsSection } from './OrderQuestionsSection'
import { OrderSummarySection } from './OrderSummarySection'
import { getErrorMessage } from './orderDetailUtils'
import ui from '../../styles/ui.module.css'
import styles from './OrderDetailPage.module.css'

export default function OrderDetailPage() {
  const { seller } = useSession()
  const { orderId = '' } = useParams<{ orderId: string }>()
  const orderQuery = useOrder(orderId)

  if (!orderId) {
    return (
      <div className={styles.detailGrid}>
        <ErrorState title="Ruta inválida" message="Falta el ID de la orden en la URL." />
      </div>
    )
  }

  if (orderQuery.isLoading) {
    return (
      <div className={styles.detailGrid}>
        <PageLoader message="Cargando detalle de la orden..." />
      </div>
    )
  }

  if (orderQuery.isError) {
    return (
      <div className={styles.detailGrid}>
        <ErrorState
          title="No se pudo cargar la orden"
          message={getErrorMessage(orderQuery.error)}
          action={
            <button className={ui.primaryButton} onClick={() => orderQuery.refetch()}>
              Intentar de nuevo
            </button>
          }
        />
      </div>
    )
  }

  if (!orderQuery.data) {
    return (
      <div className={styles.detailGrid}>
        <EmptyState title="Orden no encontrada" message="No se retornó información para esta orden." />
      </div>
    )
  }

  const { order, questions } = orderQuery.data

  return (
    <div className={styles.detailGrid}>
      <Link className={styles.backLink} to="/">
        ← Volver
      </Link>
      <OrderSummarySection order={order} />
      <OrderItemsSection order={order} />
      <OrderQuestionsSection order={order} questions={questions} sellerId={seller.id ?? order.sellerId} />
      <button className={styles.secondaryButton} type="button" onClick={() => window.print()}>
        Imprimir
      </button>
    </div>
  )
}
