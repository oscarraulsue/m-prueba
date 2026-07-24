import { Link } from 'react-router-dom'

import { ImportanceBadge } from '../../components/Badges'
import { EmptyState, ErrorState, PageLoader } from '../../components/StateViews'
import { useUnresolvedQuestions } from '../../hooks/useUnresolvedQuestions'
import { formatDate } from '../../utils/formatDate'
import { getErrorMessage } from './dashboardUtils'
import styles from './QuestionsTab.module.css'

interface QuestionsTabProps {
  sellerId: string
}

export function QuestionsTab({ sellerId }: QuestionsTabProps) {
  const unresolvedQuery = useUnresolvedQuestions()

  if (unresolvedQuery.isLoading) {
    return <PageLoader message="Calculando ranking de preguntas..." />
  }

  if (unresolvedQuery.isError) {
    return (
      <ErrorState
        title="No se pudieron cargar las preguntas"
        message={getErrorMessage(unresolvedQuery.error)}
        action={
          <button type="button" onClick={() => unresolvedQuery.refetch()}>
            Reintentar
          </button>
        }
      />
    )
  }

  // The unresolved endpoint is global; the dashboard filters client-side by
  // the active seller. Documented trade-off: see README ("cross-seller
  // data exposure" section) for the production evolution (sellerId query
  // param or token-derived scoping).
  const sellerUnresolvedQuestions = (unresolvedQuery.data ?? []).filter(
    (result) => result.order.sellerId === sellerId,
  )

  if (sellerUnresolvedQuestions.length === 0) {
    return <EmptyState title="No hay preguntas pendientes" message="Todas las preguntas del comprador están resueltas." />
  }

  return (
    <div className={styles.list}>
      {sellerUnresolvedQuestions.map(({ question, order, importance }) => (
        <Link key={question.id} to={`/orders/${order.id}`} className={styles.item}>
          <div className={styles.itemHeader}>
            <strong>{order.buyer.name}</strong>
            <ImportanceBadge level={importance.level} />
          </div>
          <p>{question.body}</p>
          <span className={styles.muted}>{formatDate(question.createdAt)}</span>
        </Link>
      ))}
    </div>
  )
}
