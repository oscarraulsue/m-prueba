import type { ImportanceLevel, OrderStatus, QuestionStatus } from '../types'
import { orderStatusLabels } from '../utils/orderStatus'
import styles from './Badges.module.css'

const questionStatusLabels: Record<QuestionStatus, string> = {
  open: 'Abierta',
  resolved: 'Resuelta',
}

const orderStatusClass: Record<OrderStatus, string> = {
  pending: styles.statusPending,
  shipped: styles.statusShipped,
  delivered: styles.statusDelivered,
  cancelled: styles.statusCancelled,
}

const questionStatusClass: Record<QuestionStatus, string> = {
  open: styles.questionOpen,
  resolved: styles.questionResolved,
}

const importanceClass: Record<ImportanceLevel, string> = {
  Critical: styles.importanceCritical,
  High: styles.importanceHigh,
  Medium: styles.importanceMedium,
  Low: styles.importanceLow,
}

export function OrderStatusBadge({ status }: { status: OrderStatus }) {
  return <span className={`${styles.badge} ${orderStatusClass[status]}`}>{orderStatusLabels[status]}</span>
}

export function QuestionStatusBadge({ status }: { status: QuestionStatus }) {
  return <span className={`${styles.badge} ${questionStatusClass[status]}`}>{questionStatusLabels[status]}</span>
}

export function ImportanceBadge({ level }: { level: ImportanceLevel }) {
  return <span className={`${styles.badge} ${importanceClass[level]}`}>{level}</span>
}
