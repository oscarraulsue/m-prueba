import { useState } from 'react'

import { Tabs } from '../../components/Tabs'
import { useSession } from '../../context/SessionContext'
import { useUnresolvedQuestions } from '../../hooks/useUnresolvedQuestions'
import { OrdersTab } from './OrdersTab'
import { QuestionsTab } from './QuestionsTab'
import styles from './DashboardPage.module.css'

export default function DashboardPage() {
  const { seller } = useSession()
  const [activeTab, setActiveTab] = useState<'orders' | 'questions'>('orders')
  const unresolvedQuery = useUnresolvedQuestions()

  const unresolvedCount = (unresolvedQuery.data ?? []).filter(
    (result) => result.order.sellerId === seller.id,
  ).length

  function changeTab(tabId: string) {
    if (tabId === 'orders' || tabId === 'questions') {
      setActiveTab(tabId)
    }
  }

  return (
    <div>
      <div className={styles.header}>
        <h1>Dashboard de {seller.name}</h1>
      </div>
      <Tabs
        activeTabId={activeTab}
        onChange={changeTab}
        tabs={[
          { id: 'orders', label: 'Órdenes', panel: <OrdersTab sellerId={seller.id} /> },
          {
            id: 'questions',
            label: 'Preguntas',
            count: unresolvedCount,
            countWarning: unresolvedCount > 0,
            panel: <QuestionsTab sellerId={seller.id} />,
          },
        ]}
      />
    </div>
  )
}
