import type { ReactNode } from 'react'
import styles from './StateViews.module.css'

export function PageLoader({ message }: { message: string }) {
  return (
    <div className={styles.stateBlock} role="status">
      <span className={styles.spinner} aria-hidden="true" />
      <p>{message}</p>
    </div>
  )
}

export function ErrorState({
  title,
  message,
  action,
}: {
  title: string
  message: string
  action?: ReactNode
}) {
  return (
    <div className={styles.stateBlock} role="alert">
      <h2>{title}</h2>
      <p>{message}</p>
      {action}
    </div>
  )
}

export function EmptyState({ title, message }: { title: string; message: string }) {
  return (
    <div className={styles.stateBlock}>
      <h2>{title}</h2>
      <p>{message}</p>
    </div>
  )
}
