import { useMemo, useState, type FormEvent } from 'react'

import { ImportanceBadge, QuestionStatusBadge } from '../../components/Badges'
import { EmptyState } from '../../components/StateViews'
import { useCreateQuestion } from '../../hooks/useCreateQuestion'
import { useReplyQuestion } from '../../hooks/useReplyQuestion'
import { useResolveQuestion } from '../../hooks/useResolveQuestion'
import type { Order, Question } from '../../types'
import { formatDate } from '../../utils/formatDate'
import { getErrorMessage } from './orderDetailUtils'
import ui from '../../styles/ui.module.css'
import styles from './OrderDetailPage.module.css'

interface OrderQuestionsSectionProps {
  order: Order
  questions: Question[]
  sellerId: string
}

export function OrderQuestionsSection({ order, questions, sellerId }: OrderQuestionsSectionProps) {
  return (
    <section className={styles.panel}>
      <div className={`${styles.panelHeader} ${styles.compact}`}>
        <h2>Preguntas del comprador</h2>
      </div>

      <CreateQuestionForm order={order} />

      {questions.length === 0 ? (
        <EmptyState title="No hay preguntas" message="Todavía no hay preguntas del comprador para esta orden." />
      ) : (
        <div className={styles.threadList}>
          {questions.map((question) => (
            <QuestionThreadItem key={question.id} question={question} order={order} sellerId={sellerId} />
          ))}
        </div>
      )}
    </section>
  )
}

function CreateQuestionForm({ order }: { order: Order }) {
  const createQuestion = useCreateQuestion()
  const [body, setBody] = useState('')
  const [productId, setProductId] = useState('')

  function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    if (!body.trim()) return

    createQuestion.mutate(
      {
        orderId: order.id,
        body: {
          sellerId: order.sellerId,
          body,
          ...(productId ? { productId } : {}),
        },
      },
      {
        onSuccess: () => {
          setBody('')
          setProductId('')
        },
      },
    )
  }

  return (
    <form className={styles.composer} onSubmit={handleSubmit}>
      <label className={styles.field}>
        Referencia de producto
        <select className={styles.select} value={productId} onChange={(event) => setProductId(event.target.value)}>
          <option value="">Pregunta sobre la orden</option>
          {order.items.map((item) => (
            <option key={item.productId} value={item.productId}>
              {item.name}
            </option>
          ))}
        </select>
      </label>
      <label className={styles.field}>
        Nueva pregunta del comprador
        <textarea
          className={styles.textarea}
          value={body}
          onChange={(event) => setBody(event.target.value)}
          placeholder="Ej: urgente, roto, reembolso, cancelado..."
        />
      </label>
      <button className={ui.primaryButton} disabled={createQuestion.isPending || !body.trim()} type="submit">
        {createQuestion.isPending ? 'Enviando...' : 'Enviar'}
      </button>
      {createQuestion.isError && (
        <small className={ui.inlineError}>{getErrorMessage(createQuestion.error)}</small>
      )}
    </form>
  )
}

function QuestionThreadItem({
  question,
  order,
  sellerId,
}: {
  question: Question
  order: Order
  sellerId: string
}) {
  const replyMutation = useReplyQuestion(order.id)
  const resolveMutation = useResolveQuestion(order.id)
  const [reply, setReply] = useState('')

  const relatedItem = useMemo(
    () => order.items.find((item) => item.productId === question.productId),
    [order.items, question.productId],
  )

  function submitReply(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    if (!reply.trim()) return

    replyMutation.mutate(
      {
        questionId: question.id,
        sellerId,
        body: reply,
      },
      { onSuccess: () => setReply('') },
    )
  }

  return (
    <article className={styles.threadCard}>
      <div className={styles.cardRow}>
        <QuestionStatusBadge status={question.status} />
        <span>{formatDate(question.createdAt)}</span>
      </div>
      <p>{question.body}</p>
      {relatedItem && <small className={styles.mutedSmall}>Producto: {relatedItem.name}</small>}

      {question.replies.length > 0 && (
        <div className={styles.replies}>
          {question.replies.map((item) => (
            <div className={styles.reply} key={item.id}>
              <strong>Respuesta del vendedor</strong>
              <p>{item.body}</p>
              <small className={styles.mutedSmall}>{formatDate(item.createdAt)}</small>
            </div>
          ))}
        </div>
      )}

      {question.status === 'open' && (
        <div className={styles.threadActions}>
          <form className={styles.replyForm} onSubmit={submitReply}>
            <input
              className={styles.input}
              value={reply}
              onChange={(event) => setReply(event.target.value)}
              placeholder="Escribe una respuesta..."
            />
            <button className={ui.primaryButton} disabled={replyMutation.isPending || !reply.trim()} type="submit">
              {replyMutation.isPending ? 'Enviando...' : 'Responder'}
            </button>
          </form>
          <button
            className={`${styles.secondaryButton} ${styles.resolveButton}`}
            disabled={resolveMutation.isPending}
            onClick={() => resolveMutation.mutate(question.id)}
            type="button"
          >
            {resolveMutation.isPending ? 'Resolviendo...' : 'Resolver'}
          </button>
        </div>
      )}
      {replyMutation.isError && <small className={ui.inlineError}>{getErrorMessage(replyMutation.error)}</small>}
      {resolveMutation.isError && <small className={ui.inlineError}>{getErrorMessage(resolveMutation.error)}</small>}
    </article>
  )
}
